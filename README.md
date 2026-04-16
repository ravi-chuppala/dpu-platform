# DPU Offload Platform

Multi-vendor DPU offload orchestration for public clouds. Tenants declare networking and security intent via Kubernetes CRDs; the platform compiles intent to a Common IR, signs it, schedules it onto a DPU, and vendor-specific agents program the hardware.

Supports NVIDIA BlueField, Intel IPU, and Xsight DPUs. v1 delivers networking + security offload. RDMA is v2, storage is v3.

## Architecture

Three planes, sharded by region.

```
  TENANT                     PLATFORM (per region)                 DPU (per device)
  ──────                     ─────────────────────                 ────────────────
  kubectl apply              ┌──────────────────┐                  ┌──────────────┐
  NetworkIntent  ──────────► │  Intent Compiler  │──► IRObject ──► │ Vendor Agent │
  SecurityIntent             │  Placement Sched. │    (signed)     │ (on ARM)     │
                             │  IR Signer        │                 │              │
                             │  Status Aggregator│◄── status ◄──── │ Reconciler   │
                             │  SPIRE (attestn)  │                 │ Local BoltDB │
                             └──────────────────┘                  └──────────────┘
                             k8s cluster (≤2k DPUs)                DPU hardware
```

**North (Tenant / Intent Plane):** tenants see only SKUs (`network-std`, `sec-stateful-fw`). Per-tenant namespace + RBAC. No knowledge of IR, vendors, or DPUs.

**Middle (Orchestration / IR Plane):** one k8s control plane per region (≤2,000 DPUs per shard). Controllers compile intent to IR, schedule it onto DPUs, sign every IR object with ed25519, and aggregate agent-reported status back to tenants.

**South (Agent / Hardware Plane):** vendor agents run on the DPU's ARM cores (host x86 is untrusted). Agents translate high-level IR to vendor primitives (DOCA, IPDK/P4, Xsight SDK) via OPI where available. Local BoltDB cache survives control-plane outages; periodic reconcile (60s) corrects drift.

**Trust boundary:** agent-to-apiserver is mTLS with SPIFFE identity bound to DPU hardware root of trust (BF DPA, Intel IPU RoT, Xsight equivalent). Every IR object is signed by the platform; agents verify before translating. Tenant isolation is enforced in hardware.

## Design Decisions

| # | Area | Decision |
|---|------|----------|
| 1 | Intent authors | Cloud tenants, declarative API (CRDs) |
| 2 | Control plane | Kubernetes, sharded per region (≤2k DPUs/shard) |
| 3 | Agent location | On the DPU (ARM cores); host untrusted |
| 4 | Common IR | High-level declarative; OPI gRPC as agent-internal south-bound |
| 5 | Capability model | Tenant-facing SKUs; DPUCapability manifests under the hood |
| 6 | Reconciliation | Agent-local BoltDB cache + periodic resync from control plane |
| 7 | Telemetry | Standard (OTel + Prometheus), vendor-normalized schema |
| 8 | Security | Zero-trust: attested agents (SPIRE) + signed IR + key rotation |
| 9 | v1 scope | Networking + Security; RDMA v2; Storage v3 |
| 10 | Scale target | ≤10k DPUs across ≤5 regional shards |
| 11 | Tenant isolation | Hardware-enforced per DPU; tenantID is a first-class IR field |

Full spec: [`docs/superpowers/specs/2026-04-15-dpu-offload-architecture-design.md`](docs/superpowers/specs/2026-04-15-dpu-offload-architecture-design.md)

## Module Structure

```
dpu-platform/
├── api/
│   ├── ir/v1/                    # Platform-internal IR types (12 CRDs)
│   │   ├── common_types.go       # IRObjectSpec envelope, Phase, Requirements, Signature
│   │   ├── vnic_types.go         # VNIC (logical NIC: MAC, VLAN, MTU, QoS)
│   │   ├── l2domain_types.go     # L2Domain (broadcast domain: VNI, flood policy)
│   │   ├── l3router_types.go     # L3Router (VRF, member L2 domains)
│   │   ├── routetable_types.go   # RouteTable (prefix -> next-hop entries)
│   │   ├── encapsulation_types.go# Encapsulation (VxLAN/Geneve overlay)
│   │   ├── firewallpolicy_types.go    # FirewallPolicy (ordered 5-tuple rules)
│   │   ├── firewallbinding_types.go   # FirewallBinding (policy -> VNIC/L2Domain)
│   │   ├── ipsectunnel_types.go  # IPsecTunnel (SA params, KMS key refs)
│   │   ├── macseclink_types.go   # MACsecLink (per-link MACsec)
│   │   ├── dpucapability_types.go     # DPUCapability (vendor, features, scale, attestation)
│   │   ├── signingkeybundle_types.go  # SigningKeyBundle (N-of-M public keys for rotation)
│   │   └── skucatalog_types.go   # SKUCatalog (tenant-visible SKU definitions)
│   └── tenant/v1/               # Tenant-facing intent types (2 CRDs)
│       ├── networkintent_types.go     # NetworkIntent (SKU + region + params)
│       └── securityintent_types.go    # SecurityIntent (same shape, security domain)
├── cmd/
│   └── admission-webhook/       # Webhook server binary (stub; fleshed out in Task 21)
├── internal/
│   ├── kms/                     # Signing key abstraction
│   │   ├── kms.go               # Signer interface (Sign, ActiveKeyID, PublicKey, etc.)
│   │   ├── memory/              # In-memory ed25519 impl (tests + dev)
│   │   └── localdev/            # Disk-backed ed25519 (PEM files, persisted active key)
│   ├── sign/                    # IR signing internals
│   │   ├── canonical.go         # Deterministic JSON (depth-aware, drops envelope signature)
│   │   └── signer.go            # SignSpec + VerifySpec helpers
│   └── webhook/                 # Admission webhook logic
│       ├── validating/          # IRObject, NetworkIntent, DPUCapability validators
│       └── signing/             # IR signing mutator
├── config/
│   └── crd/bases/               # Generated CRD YAML manifests (14 files)
├── test/
│   ├── scaffold/                # Repo structure invariant tests
│   └── golden/                  # CRD schema regression tests
├── docs/superpowers/
│   ├── specs/                   # R2 architecture spec
│   └── plans/                   # Master roadmap + Subsystem 1 TDD plan
├── Makefile
├── DESIGN.md                    # UI design system (operator dashboard + dev portal)
└── go.mod                       # github.com/dpu-platform/platform
```

## CRD Types

### API Group: `ir.dpu.platform/v1` (platform-internal)

Every IR kind embeds `IRObjectSpec` which carries:
- `tenantID` (first-class, maps to hardware isolation primitives)
- `requirements` (features + scale hints for the placement scheduler)
- `boundDPU` (set by the scheduler after placement)
- `signature` (ed25519, set by the IR Signer admission webhook)

**Networking kinds:** VNIC, L2Domain, L3Router, RouteTable, Encapsulation
**Security kinds:** FirewallPolicy, FirewallBinding, IPsecTunnel, MACsecLink
**Platform kinds:** DPUCapability, SigningKeyBundle, SKUCatalog

### API Group: `tenant.dpu.platform/v1` (tenant-facing)

Namespaced (per-tenant). Tenants create these; the Intent Compiler reads them.

- `NetworkIntent` (SKU + region + parameters)
- `SecurityIntent` (same shape, security-focused SKUs)

## Signing and Security Model

```
  Intent Compiler writes IRObject
            │
            ▼
  ┌─────────────────────┐
  │  IR Signer Webhook   │  (mutating admission webhook)
  │  1. Clear stale sig  │
  │  2. Canonicalize spec│  (depth-aware: drops only envelope-level signature)
  │  3. ed25519 Sign     │  (via KMS Signer interface)
  │  4. Write spec.sig   │
  └─────────────────────┘
            │
            ▼
  IRObject stored in etcd (signature in spec.signature)
            │
            ▼
  ┌─────────────────────┐
  │  Vendor Agent (DPU)  │
  │  1. Verify signature │  (against SigningKeyBundle public keys)
  │  2. Reject if invalid│
  │  3. Translate to HW  │
  └─────────────────────┘
```

**Key rotation (N-of-M):** up to 3 public keys trusted simultaneously via `SigningKeyBundle`. Quarterly rotation with a 7-day overlap window. Compromised key: out-of-cycle rotation with 24h re-sign.

**Admission validators:**
- `IRObjectValidator`: rejects IR without `tenantID`, empty features, or missing `tenant-isolation` capability
- `NetworkIntentValidator`: rejects unknown SKUs (looks up `SKUCatalog` CRD at admission)
- `DPUCapabilityValidator`: rejects DPUs without `tenant-isolation`, unknown vendor, missing SPIFFE ID

## Build

**Prerequisites:** Go 1.25+, `make`

```bash
# Generate deepcopy methods and CRD YAML manifests
make generate manifests

# Run all tests
make test

# Format + vet
make fmt vet

# Build the admission-webhook binary
make build
```

**Direct commands:**

```bash
go test ./...                    # 49+ tests across 9 packages
go build -o bin/admission-webhook ./cmd/admission-webhook
go tool controller-gen object paths="./api/..."
go tool controller-gen crd paths="./api/..." output:crd:artifacts:config=config/crd/bases
```

## Testing

Tests are organized by package and written test-first (RED-GREEN-REFACTOR):

| Package | Tests | Coverage focus |
|---|---|---|
| `api/ir/v1` | ~30 | Field preservation, scheme registration, IRSpec() accessors |
| `api/tenant/v1` | ~8 | Field preservation, status round-trip, scheme registration |
| `internal/kms/memory` | 5 | Sign/verify round-trip, key rotation (N-of-M), post-removal rejection |
| `internal/kms/localdev` | 3 | Disk persistence, active-key stability across restart (20-iteration check) |
| `internal/sign` | 8 | Canonical JSON determinism, depth-aware signature drop, SignSpec/VerifySpec |
| `internal/webhook/signing` | 4 | Mutator signs all 9 IR kinds, replaces stale signatures, round-trip verify |
| `internal/webhook/validating` | 13 | IRObject envelope, NetworkIntent SKU lookup, DPUCapability vendor+tenant-isolation |
| `test/scaffold` | 4 | Go module path, Makefile targets, .gitignore patterns, controller-gen pin |
| `test/golden` | 1 | VNIC CRD manifest structural invariants |

## Deployment Model

This is a Kubernetes operator, not a standalone service. Deployment into a k8s cluster follows the kubebuilder pattern:

### Development (kind cluster)

```bash
# 1. Create a kind cluster
kind create cluster --name dpu-platform-dev

# 2. Install CRDs
kubectl apply -f config/crd/bases/

# 3. Build and load the webhook image
docker build -t dpu-platform/admission-webhook:dev -f Dockerfile .
kind load docker-image dpu-platform/admission-webhook:dev --name dpu-platform-dev

# 4. Deploy the webhook (config/webhook/manifests.yaml, once Task 22 ships)
kubectl apply -f config/webhook/manifests.yaml
```

### Production

```
  ┌──────────────────────────────────────────────────────┐
  │  Regional k8s Cluster (one per region, ≤2k DPUs)     │
  │                                                      │
  │  Namespace: dpu-platform                             │
  │  ┌─────────────────┐  ┌──────────────────────────┐   │
  │  │ admission-webhook│  │ intent-compiler (sub 2)  │   │
  │  │ (Deployment)     │  │ scheduler (sub 3)        │   │
  │  │  - validates IR  │  │ status-aggregator (sub 4)│   │
  │  │  - signs IR      │  │ SPIRE server (sub 5)     │   │
  │  │  - validates     │  └──────────────────────────┘   │
  │  │    intents+caps  │                                 │
  │  └─────────────────┘                                  │
  │                                                      │
  │  CRDs: 14 (ir.dpu.platform + tenant.dpu.platform)    │
  │  SigningKeyBundle: regional ed25519 keys via KMS      │
  │  SKUCatalog: operator-maintained SKU definitions      │
  │                                                      │
  │  Per-tenant namespaces: tenant-<id>/                  │
  │    NetworkIntent, SecurityIntent CRs                  │
  └──────────────────────────────────────────────────────┘
            │
            │ mTLS (SPIFFE, DPU hardware-attested)
            ▼
  ┌──────────────────────────────┐
  │  DPU (ARM cores)             │
  │  Vendor Agent (one of:       │
  │    agent-bf / agent-ipu /    │
  │    agent-xsight)             │
  │  Local BoltDB for IR cache   │
  │  OTel telemetry exporter     │
  └──────────────────────────────┘
```

**Container image:** `ghcr.io/<org>/admission-webhook:<tag>` (or your registry). Multi-arch (`amd64` for control plane, `arm64` for DPU agents).

**Scaling:** add regional shards (each a separate k8s cluster) when a shard exceeds 1,500 DPUs. Global tenant API gateway routes intents to the correct region.

**Disaster recovery:** intent state backed up to regional object store every 5 min (RPO 5 min). Dataplane survives independently (RTO 0 for forwarding; RTO 30 min for control plane).

## Roadmap

The platform is built in 11 subsystems. **Subsystem 1 (this module) is the foundation** that every other subsystem depends on.

```
  Phase 1 (foundation)    Phase 2 (control plane)    Phase 3 (agents)       Phase 4 (ops)
  ────────────────────    ──────────────────────     ──────────────────     ────────────
  [1] IR & CRD       ──► [2] Intent Compiler    ──► [7] BlueField Agent ─► [11] HIL Tests
      Foundation      ──► [3] Scheduler          ──► [8] Intel IPU Agent
                      ──► [4] Status Aggregator  ──► [9] Xsight Agent
                          [5] Attestation (SPIRE)    [10] Telemetry
                      ──► [6] Agent Core Library
```

| Phase | Subsystems | What it delivers |
|---|---|---|
| 1 | 1 (this) | CRD schemas, signing, admission webhooks, KMS abstraction |
| 2 | 2, 3, 4 | Tenant intent compiles to IR, schedules onto DPUs, status rolls up. Demoable in kind with fake agents. |
| 3 | 5, 6, 7, 8, 9 | Real DPU agents. First packets on hardware. |
| 4 | 10, 11 | Telemetry normalization, hardware-in-loop tests, vendor conformance suite. |

Full roadmap: [`docs/superpowers/plans/2026-04-15-master-roadmap.md`](docs/superpowers/plans/2026-04-15-master-roadmap.md)

## Current Status

**Subsystem 1: 22 of 26 tasks complete.**

Done:
- All 14 CRD types defined, generated, manifested
- KMS Signer interface + in-memory + disk-backed ed25519 implementations
- Canonical JSON with depth-aware envelope filtering (security-hardened post /cso audit)
- SignSpec/VerifySpec with ed25519 + base64 + ErrInvalidSignature sentinel
- IRObject validator (tenantID + tenant-isolation invariant)
- NetworkIntent validator (SKU existence lookup at admission)
- DPUCapability validator (vendor enum + tenant-isolation + SPIFFE ID)
- Signing mutator (covers all 9 IR kinds)
- Golden CRD regression test
- Scaffold invariant tests

Remaining (Tasks 21, 22, 24, 25):
- Webhook server binary (wires validators + mutator into controller-runtime admission server)
- Webhook k8s manifests + kind E2E integration test
- CI workflow (`.github/workflows/ci.yml`) + `make all` target
- Subsystem 1 exit demo script

## License

TBD
