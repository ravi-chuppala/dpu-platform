# DPU Offload Platform — Architecture & Design

**Date:** 2026-04-15
**Status:** Draft for review
**Scope:** Multi-vendor DPU offload orchestration for a public cloud. Supports NVIDIA BlueField, Intel IPU, and Xsight. Offload domains: networking, RDMA/RoCEv2, storage, security. v1 delivers networking + security.

---

## 1. Goals & Non-Goals

### Goals
- Tenants express what they want via a declarative API; the platform realizes it on DPU hardware.
- A single Common IR decouples tenant intent from vendor-specific programming.
- Adding a 4th vendor requires only a new agent, no changes to controllers or IR.
- Public-cloud-grade security: attested agents, signed IR, per-tenant isolation.
- Dataplane keeps forwarding during control-plane partitions.

### Non-Goals (v1)
- RDMA/RoCEv2 and storage offload (planned v2 and v3).
- Cross-vendor live migration of offloaded state.
- Tenant-authored low-level IR (tenants only see SKUs).
- Deep telemetry (IPFIX/sFlow, on-demand packet capture) — planned v2.

---

## 2. Decision Summary

| # | Area | Decision |
|---|------|----------|
| 1 | Intent authors | Cloud tenants, declarative API |
| 2 | Control-plane substrate | Kubernetes — CRDs + controllers |
| 3 | Agent location | On the DPU (ARM cores); host untrusted |
| 4 | IR level | High-level declarative, resource-oriented |
| 5 | Capability handling | Tenant-facing SKUs; capability manifests under the hood |
| 6 | Reconciliation | Agent-local cache + periodic resync from control plane |
| 7 | Telemetry | Standard (OTel + Prometheus), vendor-normalized schema |
| 8 | Security | Zero-trust — attested agents (SPIRE) + signed IR |
| 9 | v1 scope | Networking + Security; RDMA v2; Storage v3 |

---

## 3. Architecture Overview

Three planes, clean separation.

### North — Tenant / Intent Plane
- Tenant API Gateway fronts per-tenant CRDs (`NetworkIntent`, `SecurityIntent`).
- Tenants see only SKUs (`network-std`, `network-rdma-premium`, `sec-stateful-fw`, …).
- Per-tenant namespace + RBAC; no tenant ever sees IR, vendors, or DPUs.

### Middle — Orchestration / IR Plane
Runs as controllers on the platform k8s cluster.
- **Intent Compiler** — pure function `(Intent, SKU) → []IR`.
- **Placement Scheduler** — binds IR to a DPU using `DPUCapability` manifests.
- **IR Signer** — signs `IRObject.spec` on admission with platform key from KMS.
- **Status Aggregator** — rolls agent-reported status back onto tenant Intent CRDs.
- **Attestation Service (SPIRE)** — issues SPIFFE IDs to agents after verifying DPU hardware attestation.

### South — Agent / Hardware Plane
On each DPU:
- Vendor Agent runs on ARM cores; watches bound IR, verifies signatures, translates to vendor primitives, programs hardware.
- Local BoltDB cache survives control-plane outages.
- Periodic reconcile (60s ± jitter) against live IR and hardware state.

### Trust boundary
Host x86 is untrusted w.r.t. the DPU. Agent ↔ kube-apiserver is mTLS with SPIFFE identity bound to DPU hardware root of trust (BF DPA, Intel IPU RoT, Xsight equivalent).

---

## 4. Components

### North
- **Tenant API Gateway** — REST/gRPC, OIDC, rate limit, CRD shim.
- **Intent CRDs** — `NetworkIntent`, `SecurityIntent` (v1).
- **SKU Catalog** — platform-operator-maintained CRD; each SKU lists capability requirements and compilation recipe.

### Middle
- **Intent Compiler Controller**
- **Capability Registry** — in-memory index of `DPUCapability` CRDs.
- **Placement Scheduler**
- **IR Signer** — admission webhook, ed25519 keys in KMS.
- **Status Aggregator Controller**
- **Attestation Service** — SPIRE server + vendor-specific node attestor plugins.

### South (per DPU)
Vendor Agent, composed of:
- IR Watcher (informer, label-filtered by `boundDPU`)
- Signature Verifier
- Translator (the only vendor-specific part)
- Local Store (BoltDB on DPU persistent storage)
- Reconciler (60s ± jitter)
- Capability Publisher (`DPUCapability` CR)
- Telemetry Exporter (OTel)
- Status Reporter

### Cross-cutting
- **Platform KMS** — IR signing key, SPIRE root material.
- **Observability** — Prometheus, OTel collector, central TSDB, structured events to SIEM.

---

## 5. Data Flow

### A. Intent admission
1. Tenant POSTs `{sku, params}` to API Gateway.
2. Gateway writes `NetworkIntent` CR into `tenant-<id>` namespace.
3. Intent Compiler reconciles: SKU Catalog lookup → emits `IRObject` CRs with `spec.requirements` and empty `boundDPU`.
4. IR Signer webhook signs `spec`.
5. Scheduler picks a DPU (capabilities + locality), writes `boundDPU`. Re-signed.
6. Intent status → `Scheduled`.

### B. Agent application
7. Agent on `dpu-<id>` sees the IR via label-selected watch.
8. Verifies signature — reject → `InvalidSignature`.
9. Translator applies via vendor SDK.
10. Agent persists IR + vendor handles to local store; writes `IRObject.status = Applied`.
11. Status Aggregator → `NetworkIntent.status = Ready`.

### C. Reconciliation (every 60s ± jitter)
12. For each local-store entry: query HW state, diff against live IR.
13. Drift → re-apply, emit `Drift` event.
14. Apiserver unreachable → run from local store; status → `Stale` after 3 missed resyncs.
15. Apiserver reachable again → full list + diff; delete orphans; apply new.

### D. Delete
16. Finalizer on Intent blocks deletion until children are torn down.
17. Compiler marks `IRObject`s for deletion; agent tears down HW; clears finalizers upward.

### E. Telemetry
18. Agent scrapes vendor-native counters, normalizes, pushes via OTel. Metrics tagged `tenant`, `intent`, `ir-object`, `dpu`.

---

## 6. Common IR

High-level, declarative, resource-oriented. Each IR object is a k8s CR:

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
  requirements:
    features: [l2-overlay, vxlan, stateful-fw]
    scale: { vnics: 1, flows: 10000 }
  boundDPU: <dpu-id>
  signature: <base64>
  <kind-specific fields>
status:
  phase: Pending|Scheduled|Applied|Degraded|Failed|Stale
  observedGeneration: <int>
  conditions: [...]
  vendorHandles: { ... }
```

### v1 Kinds

**Networking**
- `VNIC` — logical NIC, attach point, VLAN/VxLAN, QoS.
- `L2Domain` — broadcast domain, VNI, flood/learn policy.
- `L3Router` — VRF, routes, next hops.
- `Encapsulation` — VxLAN/Geneve overlay config.
- `RouteTable` — prefix → next-hop.

**Security**
- `FirewallPolicy` — ordered 5-tuple rules, stateful flag.
- `FirewallBinding` — binds policy to VNIC/L2Domain + direction.
- `IPsecTunnel` — endpoints, SA params, key refs to KMS, SPI.
- `MACsecLink` — CAK refs, cipher suite, attach to VNIC.

### Why this works across vendors
- Fields describe *what*, never *how*.
- `requirements` lets the scheduler refuse unsupported placements.
- `vendorHandles` in status is opaque; no vendor concepts leak into spec.
- `signature` covers the whole `spec` except itself.

### Versioning
`v1 → v1beta2 → v2` with conversion webhooks.

---

## 7. Per-Vendor Agent Structure

Shared scaffolding (`pkg/agent/core`) is one library. Only Translator + Capability Publisher + Attestor plugin differ per vendor.

### BlueField (`pkg/agent/bf`)
- DOCA Flow (L2/L3/VxLAN/ACL), DOCA IPsec, DOCA Firewall.
- VNICs via SF / representor ports. MACsec via netlink.
- Capabilities from DOCA version + `mlxconfig` + firmware query.
- Telemetry: DOCA Telemetry Service → normalized schema.
- Attestation: BF DPA measured-boot → SPIRE node attestor plugin.

### Intel IPU (`pkg/agent/ipu`)
- IPDK (P4Runtime + gNMI). P4 pipeline pre-loaded at provisioning; agent writes table entries.
- IPsec via Intel crypto offload. Firewall via P4 match-action (stateful extern).
- Capabilities derived from loaded P4 program + firmware query.
- Telemetry: IPDK gNMI + P4 counters.
- Attestation: Intel IPU RoT + TDX/SGX quote where available.

### Xsight (`pkg/agent/xsight`)
- Xsight SDK (API-based, not P4-entry-based).
- IPsec gated per-SKU by capability manifest.
- Telemetry: Xsight counters via SDK.
- Attestation: vendor RoT equivalent.

### DPUCapability example
```yaml
apiVersion: ir.dpu.platform/v1
kind: DPUCapability
metadata:
  name: dpu-rack7-slot3
spec:
  vendor: bluefield
  model: BF3
  features: [vxlan, geneve, stateful-fw, ipsec-aes-gcm-256, macsec]
  scale: { vnics: 1024, flows: 1000000 }
  firmware: "32.39.2048"
  host: host-rack7-slot3
  attestation:
    spiffeID: spiffe://platform/dpu/rack7/slot3
```

### Adding a 4th vendor
New `pkg/agent/<vendor>` implementing the `Translator` interface + capability publisher + attestor plugin. No controller changes.

---

## 8. Error & Failure Handling

### Intent-level
- Invalid SKU/params → rejected at admission by validating webhook.
- No DPU satisfies requirements → `Unschedulable` with reason, surfaced to tenant.

### IR application (agent-side)
- Invalid signature → `InvalidSignature`, security event, no retry.
- Transient vendor error → exp backoff, cap at 5 min, bounded retry budget.
- Partial apply → Translator owns rollback; if rollback fails → `Degraded`.

### Agent failures
- Crash → systemd restart on DPU; local store survives; full reconcile on boot.
- Unreachable from control plane → Intent status `Stale` after 3 missed resyncs; dataplane keeps forwarding.
- DPU hardware failure → out-of-band monitor deletes `DPUCapability`; scheduler moves IR where locality permits.

### Control-plane failures
- kube-apiserver outage → agents run from local cache; no new intents.
- IR Signer / KMS outage → new intents blocked; existing IR unaffected; pageable.
- Scheduler outage → new intents stuck `Pending`.

### Drift
- Re-apply on detection. 3 consecutive failures → `Degraded`, escalate.

### Upgrades
- Agent restart fast (<5s); not in dataplane. CRD skew via conversion webhooks.
- SKU recipe changes versioned; existing intents pinned until explicit bump.

---

## 9. Testing Strategy

### Unit
- Intent Compiler: golden-file tests across SKU × parameter matrix.
- Translator: table-driven per vendor, SDK mocked.
- Signature, capability matching, reconciler diff.

### Integration (no hardware)
- Per-vendor SDK fakes with observable state.
- Kind-based end-to-end: real controllers, fake agents, full intent → status flow.

### Hardware-in-loop (HIL)
- Lab rack, one DPU per vendor. Nightly SKU-matrix run. Traffic gen (TRex for v1; `ib_send_bw` v2; `nvme-cli` v3).
- Chaos: kill agent mid-apply, partition apiserver, revoke attestation, corrupt local store.

### Conformance
- Vendor Conformance Suite: any new vendor agent must pass before production. Protects the abstraction.

### Security
- Fuzz IR Signer/verifier.
- Attestation with tampered evidence.
- Tenant isolation: cross-tenant visibility and traffic denied by default.

---

## 10. Phasing

- **v1 (this spec):** Networking + Security, all three vendors. Tenant SKUs for basic VPC, overlays, stateful firewall, IPsec, MACsec.
- **v2:** RDMA/RoCEv2 — `RDMAQueuePair`, `RDMANetwork` IR kinds; congestion telemetry; `ib_send_bw` in HIL.
- **v3:** Storage — `NVMeNamespace`, `NVMeSubsystem`, `StorageTarget` IR kinds; NVMe-oF offload; `nvme-cli` in HIL.

Each phase follows its own spec → plan → implementation cycle.

---

## 11. Open Items

- Exact ed25519 vs. ECDSA choice for IR signing (ops preference + HSM support).
- Which KMS (cloud-native vs. Vault) for signing keys — deployment-dependent.
- Per-vendor attestation plugin detail — needs a spike per vendor before v1 implementation plan.
- SKU catalog governance: who can add SKUs, change-review process.
