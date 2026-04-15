# DPU Offload Platform — Architecture & Design

**Date:** 2026-04-15
**Revision:** 2 (post CEO-review)
**Status:** Draft for review
**Scope:** Multi-vendor DPU offload orchestration for a public cloud. Supports NVIDIA BlueField, Intel IPU, and Xsight. Offload domains: networking, RDMA/RoCEv2, storage, security. v1 delivers networking + security.

---

## 1. Goals & Non-Goals

### Goals
- Tenants express what they want via a declarative API; the platform realizes it on DPU hardware.
- A single Common IR decouples tenant intent from vendor-specific programming.
- Adding a 4th vendor requires only a new agent.
- Public-cloud-grade security: attested agents, signed IR, per-tenant isolation enforced *in hardware*.
- Dataplane keeps forwarding during control-plane partitions.
- v1 target scale: **≤10,000 DPUs across ≤5 regional shards**, each shard ≤2,000 DPUs.

### Non-Goals (v1)
- RDMA/RoCEv2 and storage offload (planned v2 and v3).
- Cross-vendor live migration of offloaded state.
- Tenant-authored low-level IR (tenants only see SKUs).
- Deep telemetry (IPFIX/sFlow, on-demand packet capture) — planned v2.
- Cross-region orchestration of a single intent (intent is region-local).

---

## 2. Decision Summary (updated)

| # | Area | Decision |
|---|------|----------|
| 1 | Intent authors | Cloud tenants, declarative API |
| 2 | Control-plane substrate | Kubernetes, **sharded — one control plane per region** |
| 3 | Agent location | On the DPU (ARM cores); host untrusted |
| 4 | IR level | High-level declarative (tenant-facing); **OPI gRPC as agent-internal south-bound** |
| 5 | Capability handling | Tenant-facing SKUs; capability manifests under the hood |
| 6 | Reconciliation | **Agent-local BoltDB cache + periodic resync from control plane** (revised from R1) |
| 7 | Telemetry | Standard (OTel + Prometheus), vendor-normalized schema |
| 8 | Security | Zero-trust — attested agents (SPIRE) + signed IR + key rotation |
| 9 | v1 scope | Networking + Security; RDMA v2; Storage v3 |
| 10 | Scale target v1 | ≤10k DPUs across ≤5 shards (≤2k DPUs/shard) |
| 11 | Tenant isolation | Hardware-enforced per DPU; tenant-ID is first-class IR field |
| 12 | Agent upgrade | Hitless (dataplane state in HW, not in agent process) |

---

## 3. Architecture Overview

Three planes, sharded by region.

### North — Tenant / Intent Plane (global)
- Tenant API Gateway is globally available; routes each intent to the owning region's shard.
- Per-tenant namespace + RBAC; tenants see only SKUs.

### Middle — Orchestration / IR Plane (per region)
Each region runs its own k8s cluster with the full controller set:
- **Intent Compiler** — `(Intent, SKU) → []IR`.
- **Placement Scheduler** — binds IR to a DPU using region-local `DPUCapability` manifests.
- **IR Signer** — admission webhook; signs with regional platform key (rotatable).
- **Status Aggregator** — rolls agent-reported status back onto tenant Intent CRDs.
- **Attestation Service (SPIRE)** — regional SPIRE server; federated trust between regions.
- **Cross-DPU State Manager** (v1 skeleton; load-bearing in v2 RDMA) — owns state spanning multiple DPUs: cross-host overlay fabric, RDMA QP pairs (v2), NVMe-oF multi-target (v3).
- **Fleet Scale Cap:** ≤2,000 DPUs per shard. Above this, provision another regional shard.

### South — Agent / Hardware Plane (per DPU)
On each DPU:
- Vendor Agent on ARM cores.
- Translates high-level IR → **OPI gRPC** (where supported) → vendor SDK calls for gaps.
- **Local BoltDB** on DPU persistent storage holds last-applied IR + hardware handles.
- Periodic reconcile (60s ± jitter) against live IR *and* hardware state.
- Survives apiserver outage: dataplane continues; agent runs from local cache; re-syncs on recovery.

### Trust boundary
Host x86 is untrusted w.r.t. the DPU. Agent ↔ kube-apiserver via mTLS with SPIFFE identity bound to DPU hardware root of trust (BF DPA, Intel IPU RoT, Xsight equivalent).

### Tenant isolation (hardware-enforced)
Every IR object carries `spec.tenantID`. Translator maps tenant-ID to vendor-native isolation primitives:
- **BlueField:** per-tenant eSwitch domain + SF (scalable function) group; ACL prefix match on `tenant_vni` metadata.
- **Intel IPU:** per-tenant VF group + P4 table match on tenant-ID metadata header.
- **Xsight:** per-tenant pipeline segment (per Xsight SDK isolation primitive).

Capability manifest MUST declare `features.tenant-isolation=true`; no DPU without it is placeable for tenant workloads.

---

## 4. Components

### North (global)
- Tenant API Gateway, Intent CRDs (per-tenant namespace), SKU Catalog.

### Middle (per region)
- Intent Compiler, Capability Registry, Placement Scheduler, IR Signer, Status Aggregator, SPIRE server, Cross-DPU State Manager.

### South (per DPU)
Agent composed of: IR Watcher, Signature Verifier, Translator (vendor-specific), OPI shim (where available), Local Store (BoltDB), Reconciler, Capability Publisher, Telemetry Exporter, Status Reporter, Upgrade Controller (hitless).

### Cross-cutting
- **Regional KMS** — holds IR signing private key per region; supports hot key rotation.
- **Observability** — Prometheus, OTel collector, central TSDB, events to SIEM (all per-region, aggregated globally read-only).
- **Provisioning service** — day-0 DPU enrollment (see §10).

---

## 5. Data Flow

### A. Intent admission
1. Tenant POSTs `{sku, params, region}` to API Gateway.
2. Gateway writes `NetworkIntent` CR into the correct regional k8s cluster, `tenant-<id>` namespace.
3. Intent Compiler emits `IRObject` CRs with `spec.tenantID`, `spec.requirements`, empty `boundDPU`.
4. IR Signer webhook signs `spec` with current regional signing key (key ID in signature).
5. Scheduler picks a DPU (capabilities + locality + `tenant-isolation` capability); writes `boundDPU`. Re-signed.
6. Intent status → `Scheduled`.

### B. Agent application
7. Agent on `dpu-<id>` sees IR via label-selected watch.
8. Verifies signature against **currently active** public keys (supports N-of-M during rotation window).
9. Translator compiles IR → OPI calls where possible, falls back to vendor SDK for gaps.
10. Agent persists IR + vendor handles to local BoltDB; writes `IRObject.status = Applied`.
11. Status Aggregator → `NetworkIntent.status = Ready`.

### C. Reconciliation (every 60s ± jitter)
12. Agent: for each local-store entry, query HW state, diff against live IR from apiserver (fallback: local cache).
13. Drift → re-apply, emit `Drift` event.
14. Apiserver unreachable → run from local store; dataplane unaffected; status `Stale` after 3 missed resyncs.
15. Apiserver reachable again → list + diff; delete orphans; apply new. Jittered per-DPU start to avoid thundering herd.

### D. Delete
16. Finalizer on Intent blocks deletion until children are torn down.
17. Compiler marks `IRObject`s for deletion; agent tears down HW; clears finalizers upward.

### E. Telemetry
18. Agent scrapes vendor-native counters, normalizes, pushes via OTel. Metrics tagged `tenant`, `intent`, `ir-object`, `dpu`, `region`.

### F. Placement failure / reschedule
19. If IR is `Scheduled` but agent never reports `Applied` within 5 min → scheduler unbinds and retries on another DPU.
20. If no DPU fits → Intent goes `Unschedulable`, surfaced to tenant.

---

## 6. Common IR

High-level, declarative, resource-oriented. Tenant-facing. Agents internally compile to OPI where possible.

```yaml
apiVersion: ir.dpu.platform/v1
kind: <ResourceKind>
metadata:
  name: <stable-hash>
  labels:
    tenant: <tenant-id>
    intent: <parent-intent>
    boundDPU: <dpu-id>
spec:
  tenantID: <tenant-id>          # first-class; translator maps to HW isolation primitive
  requirements:
    features: [l2-overlay, vxlan, stateful-fw, tenant-isolation]
    scale: { vnics: 1, flows: 10000 }
  boundDPU: <dpu-id>
  signature:
    keyID: <rotating-key-id>      # lets agent pick from N-of-M active keys
    value: <base64>
  <kind-specific fields>
status:
  phase: Pending|Scheduled|Applied|Degraded|Failed|Stale|Unschedulable
  observedGeneration: <int>
  conditions: [...]
  vendorHandles: { ... }          # opaque to controller
  opiHandles: { ... }             # set when agent used OPI path
```

### v1 Kinds

**Networking:** `VNIC`, `L2Domain`, `L3Router`, `Encapsulation`, `RouteTable`
**Security:** `FirewallPolicy`, `FirewallBinding`, `IPsecTunnel`, `MACsecLink`

### OPI alignment (agent-internal south-bound)
Where OPI gRPC has a definition (networking: EVPN, bridge, port; security: IPsec SA; storage v3: NVMe subsystem), the agent's translator produces OPI calls first and the OPI shim dispatches to vendor-specific OPI implementations. For gaps, the translator calls vendor SDKs directly. Over time, more of the translator moves to OPI as vendors mature their OPI implementations.

### Versioning
`v1 → v1beta2 → v2` with conversion webhooks. Signing format versioned independently.

---

## 7. Per-Vendor Agent Structure

Shared scaffolding (`pkg/agent/core`) plus per-vendor translators. OPI shim is shared across all vendors where vendors provide OPI implementations.

### BlueField (`pkg/agent/bf`)
- Primary path: NVIDIA's OPI-BF implementation.
- Fallback: DOCA Flow, DOCA IPsec, DOCA Firewall, netlink MACsec.
- Tenant isolation: per-tenant eSwitch domain + SF group.
- Attestation: BF DPA measured-boot → SPIRE node attestor plugin.

### Intel IPU (`pkg/agent/ipu`)
- Primary path: Intel's OPI-IPDK bridge (where mature; partial in 2026).
- Fallback: IPDK P4Runtime + gNMI direct.
- Tenant isolation: per-tenant VF group + P4 match on tenant-ID metadata header.
- Attestation: Intel IPU RoT + TDX/SGX quote where available.

### Xsight (`pkg/agent/xsight`)
- Primary path: Xsight SDK (OPI alignment per vendor roadmap).
- Tenant isolation: per-tenant pipeline segment.
- IPsec gated per-SKU by capability manifest (known gap).
- Attestation: vendor RoT equivalent.

### `DPUCapability` example
```yaml
apiVersion: ir.dpu.platform/v1
kind: DPUCapability
metadata:
  name: dpu-rack7-slot3
  labels:
    region: us-east-1
spec:
  vendor: bluefield
  model: BF3
  features:
    - vxlan
    - geneve
    - stateful-fw
    - ipsec-aes-gcm-256
    - macsec
    - tenant-isolation
    - opi-v1.2
  scale: { vnics: 1024, flows: 1000000 }
  firmware: "32.39.2048"
  host: host-rack7-slot3
  shard: us-east-1-shard-2
  attestation:
    spiffeID: spiffe://platform/us-east-1/dpu/rack7/slot3
```

### Adding a 4th vendor
New `pkg/agent/<vendor>` + attestor plugin. If the vendor implements OPI, most of the translator is already written.

---

## 8. Security & Key Rotation

### Zero-trust baseline
- mTLS everywhere; SPIFFE identity bound to DPU hardware RoT.
- Every IR is signed; agent verifies before translating.
- Tenant isolation enforced in hardware (not in control plane).

### Key rotation — IR signing
- **N-of-M active keys** pattern: up to 3 public keys trusted at any time; private signing key rotated quarterly.
- Rotation procedure:
  1. KMS generates `key-N+1`. Public key pushed to a `SigningKeyBundle` CRD watched by every agent.
  2. After 1-hour propagation, IR Signer switches `active` to `key-N+1`. Existing IR continues to verify under `key-N` (still trusted).
  3. 7-day overlap: IR Signer re-signs existing live IR under `key-N+1` in batches.
  4. After re-sign complete, `key-N` removed from `SigningKeyBundle`; agents stop trusting it.
- Compromise: out-of-cycle rotation uses same procedure, shorter overlap (1h propagation, 24h re-sign).

### Key rotation — SPIRE / attestation
- SPIRE upstream CA rotated via standard SPIRE rotation (joint with platform PKI cadence).
- DPU attestation certs renewed daily; shorter TTL than SPIRE default.
- Compromised DPU: revoked by deleting its SPIFFE entry; agent's mTLS connections drop within seconds; `DPUCapability` garbage-collected by controller.

### Tenant-to-tenant side-channel
Partially mitigated:
- Per-tenant queue isolation in hardware (where DPU supports it).
- Dedicated-DPU SKU for tenants that require no co-residency (premium pricing).
- Documented: shared-DPU SKUs are *not* safe against timing-side-channel attacks; tenants needing that guarantee buy dedicated-DPU.

### Audit
All IR sign/verify events, attestation events, cross-DPU state changes → SIEM.

---

## 9. Error & Failure Handling

### Intent-level
- Invalid SKU/params → rejected at admission.
- No DPU fits → `Unschedulable`, reason surfaced.

### IR application (agent-side)
- Invalid signature (any active key) → `InvalidSignature`, security event, no retry.
- Transient vendor error → exp backoff, cap at 5 min, bounded retry budget.
- OPI call fails → fall back to vendor SDK path; emit `OPIFallback` event.
- Partial apply → Translator owns rollback; rollback failure → `Degraded`.

### Agent failures
- Crash → systemd restart; local store survives; full reconcile on boot.
- Unreachable → `Stale` after 3 missed resyncs; dataplane keeps forwarding.
- Hardware failure → out-of-band monitor deletes `DPUCapability`; scheduler moves IR.

### Control-plane failures
- kube-apiserver outage → agents run from local cache.
- IR Signer / KMS outage → new intents blocked; existing IR unaffected; pageable.
- Scheduler outage → new intents stuck `Pending`.
- Regional k8s loss → **see §11 DR**.

### Hitless agent upgrade
- Dataplane state lives in hardware, not in the agent process.
- Upgrade procedure:
  1. New agent binary deployed to DPU (side-by-side with old, different systemd unit).
  2. New agent starts in observe-only mode: reads local store, queries HW state, verifies match.
  3. Old agent stops (releases k8s watch + status writer lock).
  4. New agent switches to active mode; no HW reprogramming needed for unchanged IR.
- Bounded window for both agents running: ≤30 seconds; old agent is read-only during overlap.
- Dataplane drop during upgrade: **zero** (HW forwarding is independent of agent process).

### Drift
- Reconcile re-applies. 3 consecutive failures → `Degraded`, escalate.

---

## 10. Deployment & Provisioning

### Day-0: DPU enrollment
1. DPU boots with factory image containing attestation keys + bootstrap config.
2. Provisioning Service (per region) receives attestation evidence over mutual-TLS bootstrap channel.
3. Provisioning verifies evidence against vendor-provided reference measurements.
4. SPIRE issues SPIFFE ID bound to DPU hardware.
5. Agent downloads current signed config bundle + current `SigningKeyBundle`.
6. Agent publishes initial `DPUCapability`; DPU enters `Ready` pool.

### Firmware updates
- Firmware rollout is out-of-band (BMC-driven), not via the agent.
- Post-update, agent re-publishes `DPUCapability`; scheduler sees changed features.
- During update window: `DPUCapability` marked `maintenance: true`; scheduler avoids placement.

### Agent upgrade
- See §9 hitless upgrade procedure.
- Rollout: 1% → 10% → 50% → 100% per region, with SLO-gated promotion.

### Migration safety
- CRD schema changes: conversion webhooks, never break old IR.
- SKU recipe changes: versioned; existing intents pinned until explicit bump.

### Rollback
- Controller rollback: standard k8s Deployment rollback (<5 min).
- Agent rollback: re-run hitless upgrade with previous binary.
- IR schema rollback: never (always additive + conversion).

---

## 11. Disaster Recovery

### Regional k8s cluster loss (total)
- **Tenant intent state:** backed up to regional object store every 5 min (velero or equivalent). RPO: 5 min.
- **IR state:** not backed up directly — derivable from intents via the compiler.
- **DPU local state:** survives k8s loss (dataplane keeps forwarding).
- **Recovery procedure:**
  1. Restore intents from backup into a fresh regional k8s cluster.
  2. Controllers re-compile → emit IR → sign → bind to existing DPUs (scheduler matches `boundDPU` from restored IR status).
  3. Agents reconcile: since local store matches restored IR, no HW reprogramming needed for unchanged state.
- **RTO target:** 30 min for control plane; **0 min for dataplane** (survives independently).

### Cross-region failover
- Out of scope for v1 — intents are region-local. A tenant's intent in region X does not automatically migrate to region Y. Tenants using multi-region resilience run intents in multiple regions independently.

### KMS loss
- Regional KMS loss blocks new intent signing. Existing IR still verifiable (public keys in `SigningKeyBundle`).
- Recovery: restore KMS from cross-region replicated backup (cloud KMS feature) or rotate to a new signing key.

---

## 12. Scale Model

v1 budget per regional shard:

| Dimension | Budget | Source |
|---|---|---|
| DPUs per shard | 2,000 | k8s apiserver watch + etcd size |
| IR objects per DPU (avg) | 50 | typical VPC + security stack |
| IR objects per shard | 100,000 | 2,000 × 50 |
| Status update rate | 20/s steady, 500/s on reconcile tick | jittered |
| Capability updates | <1/s | only on firmware/config change |
| kube-apiserver load | ~1,000 req/s sustained | manageable for standard cluster |
| Telemetry (OTel) | ~10 KB/s per DPU | 20 MB/s per shard |

**Headroom:** apiserver and etcd tuned for ≥3× these numbers. Load-testing target: 6,000 DPUs per shard in synthetic CI before v1 sign-off.

**Sharding rule:** add a new regional shard when current shard exceeds 1,500 DPUs (75% of budget).

**Global cap v1:** 5 shards × 2,000 DPUs = 10,000 DPUs. Beyond that is v2 scale work.

---

## 13. Testing Strategy

### Unit
- Intent Compiler: golden-file tests across SKU × parameter matrix.
- Translator: table-driven per vendor; both OPI-path and SDK-fallback covered.
- Signature verify (including rotation/N-of-M), capability matching, reconciler diff.
- Key rotation state machine.

### Integration (no hardware)
- **Vendor SDK fakes are their own deliverable.** Scoped and staffed explicitly (~2 months engineer time per vendor). Three fakes: `fake-doca`, `fake-ipdk`, `fake-xsight`. Each exposes observable state + fault injection.
- Kind-based E2E: real controllers, fake agents, intent → status flow.
- Multi-tenant isolation tests: assert cross-tenant flows blocked in fake HW state.

### Hardware-in-loop (HIL)
- Lab rack, one DPU per vendor.
- Nightly: v1 SKU matrix with TRex packet generation (v2 adds `ib_send_bw`, v3 `nvme-cli`).
- Chaos: kill agent mid-apply, partition apiserver, revoke attestation, corrupt local store, rotate signing key during live ops, force OPI→SDK fallback.

### Scale tests
- Synthetic fleet: 6,000 fake agents per shard, verify apiserver/etcd headroom.
- Thundering herd: simulate apiserver recovery, assert jittered resync keeps apiserver <3× steady load.

### Conformance
- **Vendor Conformance Suite** — any new vendor agent must pass before production. Protects the abstraction. Runs against both OPI and SDK paths.

### Security
- Fuzz IR Signer/verifier (all key-rotation states).
- Attestation with tampered evidence.
- Cross-tenant side-channel tests on shared DPU (document which DPUs/SKUs pass).
- Key rotation under live load.

### DR drills
- Quarterly regional k8s restore drill: back up, destroy, restore, verify `Ready` in ≤30 min.

---

## 14. Phasing

- **v1 (this spec):** Networking + Security, all three vendors. Sharded k8s (≤10k DPUs). Hitless agent upgrade, key rotation, DR runbook. Tenant-isolation enforced in HW.
- **v2:** RDMA/RoCEv2 — `RDMAQueuePair`, `RDMANetwork` IR kinds; Cross-DPU State Manager promoted from skeleton to load-bearing; congestion telemetry; `ib_send_bw` in HIL.
- **v3:** Storage — `NVMeNamespace`, `NVMeSubsystem`, `StorageTarget`; NVMe-oF offload; `nvme-cli` in HIL; per-tenant data-at-rest keys.

Each phase follows its own spec → plan → implementation cycle.

---

## 15. Known Risks

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Xsight OPI support lags → translator bloat for Xsight | Med | Med | Accept: per-vendor translator quality will be uneven; plan for ongoing investment. |
| SDK fakes become a 6-month project, not 2 months | Med | High | Gate v1 timeline on fake readiness; pre-work starts now. |
| DPU ARM cores insufficient for agent + OPI + telemetry | Low | High | Perf-budget the agent (<10% ARM CPU p99); profile early on all three vendors. |
| Multi-tenant hardware isolation primitives differ materially in security guarantees across vendors | High | High | Per-vendor security review; SKU differentiation (shared vs dedicated DPU) priced accordingly. |
| Shard boundary at 2k DPUs forces operational complexity (multiple control planes per region) | Med | Med | Standard k8s multi-cluster tooling (Cluster API, fleet); pain is familiar, not novel. |
| v2 RDMA forces IR redesign | Med | High | Cross-DPU State Manager skeleton in v1 reduces blast radius; IR versioned. |
| Vendor attestation RoT maturity varies | Med | Med | SPIRE plugin per vendor; for weak RoT, additional out-of-band checks. |

---

## 16. Open Items

- Exact ed25519 vs. ECDSA choice for IR signing (ops preference + HSM support).
- Which KMS (cloud-native vs. Vault) for signing keys — deployment-dependent.
- Per-vendor attestation plugin detail — spike per vendor before v1 implementation plan.
- SKU catalog governance: who can add SKUs, change-review process.
- Telemetry deep-dive (v2): IPFIX/sFlow, on-demand packet capture.
- Pricing model for dedicated-DPU SKUs — product decision.

---

## Appendix A — Delta from Revision 1

- R1 Q6 (reconciliation) changed from "K8s-native, stateless agent" to "local BoltDB cache + periodic resync." Driver: CEO-review flagged thundering-herd risk at public-cloud scale.
- Added sharded control plane (≤2k DPUs/shard); previously unspecified scale model.
- Added tenant isolation as HW-enforced, first-class IR field.
- Added OPI as agent-internal south-bound below the high-level tenant IR.
- Added hitless agent upgrade (§9), day-0 provisioning (§10), DR (§11), scale model (§12), risks (§15).
- Added signing key rotation procedure (§8).
- SDK fakes scoped as explicit deliverable, not hand-waved (§13).
