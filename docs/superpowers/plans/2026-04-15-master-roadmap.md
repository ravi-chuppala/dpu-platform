# DPU Offload Platform — Master Roadmap

**Date:** 2026-04-15
**Source spec:** `docs/superpowers/specs/2026-04-15-dpu-offload-architecture-design.md` (R2)
**Purpose:** Dependency-ordered map of all 11 subsystems. This is NOT an executable plan. It defines contracts between subsystems so detailed TDD plans can be written for each subsystem as its predecessors land.

---

## Why This Document Exists

The R2 spec covers ~11 independently-buildable subsystems. Writing 11 bite-sized TDD plans upfront is a failure mode: later-subsystem plans reference interfaces that don't exist yet, so every step becomes a placeholder or a guess that decays once predecessor code ships.

Instead:
- This roadmap locks the **contracts** (Go interfaces, CRD schemas, gRPC service definitions) each subsystem exposes to its consumers.
- A detailed TDD plan is written for one subsystem at a time, starting with Subsystem 1. When it lands, Subsystem 2's plan is written against the real code.
- This is how Cilium, Istio, OVN-K, Temporal, and every comparable platform actually shipped.

---

## Subsystem Catalog

| # | Subsystem | Sizing (CC+gstack) | Depends on | Parallelizable with |
|---|---|---|---|---|
| 1 | IR & CRD Foundation | L | — | — (foundation) |
| 2 | Intent Compiler + SKU Catalog | M | 1 | 3, 4, 5, 6 |
| 3 | Placement Scheduler + Capability Registry | M | 1 | 2, 4, 5, 6 |
| 4 | Status Aggregator | S | 1 | 2, 3, 5, 6 |
| 5 | Attestation Service (SPIRE + vendor plugins) | L | — (mostly standalone) | 1, 2, 3, 4, 6 |
| 6 | Agent Core Library (`pkg/agent/core`) | L | 1 | 2, 3, 4, 5 |
| 7 | BlueField Agent | L | 6, 5 (attestor plugin) | 8, 9 |
| 8 | Intel IPU Agent | L | 6, 5 | 7, 9 |
| 9 | Xsight Agent | L | 6, 5 | 7, 8 |
| 10 | Telemetry Normalization Pipeline | M | 6 | 7, 8, 9 |
| 11 | HIL Test Harness + Vendor Conformance Suite | M | 6, 7 (at least one agent landed) | — |

**Sizing calibration (with CC+gstack):** S = 1–2 days, M = 3–5 days, L = 1–2 weeks. A human-only team multiplies by 10–20×.

---

## Dependency Graph

```
            ┌──────────────────────────────────────────────────┐
            │  1. IR & CRD Foundation  (types, webhooks, KMS)  │
            └──────────────────────────────────────────────────┘
                 │          │          │          │
     ┌───────────┘          │          │          └───────────┐
     ▼                      ▼          ▼                      ▼
┌─────────────┐   ┌──────────────┐   ┌──────────┐   ┌─────────────────┐
│ 2. Compiler │   │ 3. Scheduler │   │ 4. Agg.  │   │ 6. Agent Core   │
└─────────────┘   └──────────────┘   └──────────┘   └─────────────────┘
                                                         │     │
                                        ┌────────────────┼─────┼─────────────────┐
                                        ▼                ▼     ▼                 ▼
                                   ┌─────────┐    ┌──────────┐  ┌──────────┐  ┌──────────────┐
                                   │ 7. BF   │    │ 8. IPU   │  │ 9. Xs.   │  │ 10. Telemetry│
                                   └─────────┘    └──────────┘  └──────────┘  └──────────────┘
                                        │                │             │
                                        └────────────────┼─────────────┘
                                                         ▼
                                             ┌─────────────────────────────┐
                                             │ 11. HIL + Conformance Suite │
                                             └─────────────────────────────┘

  ┌──────────────────────────────────────────────────────────────────────┐
  │ 5. Attestation Service (SPIRE)                                       │
  │    standalone; vendor plugins land with their respective agents (7-9) │
  └──────────────────────────────────────────────────────────────────────┘
```

---

## Monorepo Layout (locks in before any subsystem plan is written)

```
dpu-platform/
├── api/                                # CRD types — Subsystem 1
│   ├── ir/v1/                          # IR objects (platform-internal)
│   │   ├── common_types.go             # IRObject envelope, requirements, signature
│   │   ├── vnic_types.go
│   │   ├── l2domain_types.go
│   │   ├── l3router_types.go
│   │   ├── encapsulation_types.go
│   │   ├── routetable_types.go
│   │   ├── firewallpolicy_types.go
│   │   ├── firewallbinding_types.go
│   │   ├── ipsectunnel_types.go
│   │   ├── macseclink_types.go
│   │   ├── dpucapability_types.go
│   │   ├── signingkeybundle_types.go
│   │   ├── skucatalog_types.go
│   │   ├── groupversion_info.go
│   │   └── zz_generated.deepcopy.go
│   └── tenant/v1/                      # Tenant-facing intents
│       ├── networkintent_types.go
│       ├── securityintent_types.go
│       ├── groupversion_info.go
│       └── zz_generated.deepcopy.go
├── cmd/                                # Binaries
│   ├── admission-webhook/              # Subsystem 1
│   ├── intent-compiler/                # Subsystem 2
│   ├── scheduler/                      # Subsystem 3
│   ├── status-aggregator/              # Subsystem 4
│   ├── agent-bf/                       # Subsystem 7
│   ├── agent-ipu/                      # Subsystem 8
│   └── agent-xsight/                   # Subsystem 9
├── internal/
│   ├── webhook/                        # Subsystem 1
│   │   ├── validating/
│   │   └── signing/
│   ├── kms/                            # Subsystem 1
│   │   ├── kms.go                      # interface
│   │   └── localdev/                   # dev impl; cloud KMS later
│   ├── compiler/                       # Subsystem 2
│   ├── scheduler/                      # Subsystem 3
│   ├── aggregator/                     # Subsystem 4
│   ├── attestation/                    # Subsystem 5
│   ├── agent/
│   │   ├── core/                       # Subsystem 6
│   │   ├── bf/                         # Subsystem 7
│   │   ├── ipu/                        # Subsystem 8
│   │   └── xsight/                     # Subsystem 9
│   └── telemetry/                      # Subsystem 10
├── config/
│   ├── crd/bases/                      # generated CRD YAMLs
│   └── webhook/
├── test/
│   ├── e2e/
│   └── hil/                            # Subsystem 11
├── tools/
│   └── tools.go                        # controller-gen, kubebuilder imports
├── Makefile
├── go.mod
└── go.sum
```

**Tech stack (locked for v1):**
- Go 1.22+
- kubebuilder / controller-runtime
- ed25519 for IR signing (simpler than ECDSA; HSM-agnostic)
- SPIRE for attestation
- BoltDB (bbolt) for agent local store (Subsystem 6)
- OpenTelemetry SDK for agent telemetry (Subsystem 10)
- Kind for controller integration tests; real DPU hardware for HIL (Subsystem 11)

---

## Contracts Each Subsystem Exposes

### Subsystem 1 — IR & CRD Foundation
**Exposes to everyone downstream:**
- **Go types:** all CRD structs in `api/ir/v1` and `api/tenant/v1`.
- **CRD manifests:** `config/crd/bases/*.yaml`.
- **KMS interface** (`internal/kms/kms.go`):
  ```go
  type Signer interface {
      Sign(ctx context.Context, keyID string, data []byte) ([]byte, error)
      ActiveKeyID(ctx context.Context) (string, error)
      ActiveKeyIDs(ctx context.Context) ([]string, error)  // N-of-M rotation
      PublicKey(ctx context.Context, keyID string) (ed25519.PublicKey, error)
  }
  ```
- **Webhooks:** validating (schema + semantic) and signing (on admission).
- **SigningKeyBundle CRD:** public keys trusted by all agents.

### Subsystem 2 — Intent Compiler
**Depends on:** Subsystem 1 CRD types, SKU Catalog schema.
**Exposes:**
- **SKU recipe format** (YAML): the compiler produces IR from `(Intent, SKU) → []IRObject`.
- Emits `IRObject` CRs with `spec.boundDPU == ""` (empty).
- Finalizers on parent intents blocking deletion until children are reaped.

### Subsystem 3 — Placement Scheduler + Capability Registry
**Depends on:** Subsystem 1 CRD types.
**Exposes:**
- Watches unbound `IRObject`s + `DPUCapability`s.
- Sets `IRObject.spec.boundDPU` based on capability match + locality.
- Admission-re-signing trigger (mutation after binding requires re-sign).

### Subsystem 4 — Status Aggregator
**Depends on:** Subsystem 1 CRD types.
**Exposes:**
- Watches `IRObject.status`; rolls up to parent `NetworkIntent.status` / `SecurityIntent.status`.
- No external API; pure reconciler.

### Subsystem 5 — Attestation Service
**Depends on:** nothing in v1 (SPIRE server is upstream).
**Exposes:**
- SPIRE server deployment + workload API.
- **Vendor node attestor plugin interface** (Go):
  ```go
  type NodeAttestor interface {
      Attest(ctx context.Context, evidence []byte) (spiffeid.ID, error)
      Verify(ctx context.Context, evidence, reference []byte) error
  }
  ```
- Plugin impls land with each vendor agent (7, 8, 9).

### Subsystem 6 — Agent Core Library (`pkg/agent/core`)
**Depends on:** Subsystem 1 CRD types.
**Exposes to vendor agents (7, 8, 9):**
- **Translator interface:**
  ```go
  type Translator interface {
      Apply(ctx context.Context, ir *irv1.IRObject) (Handles, error)
      Delete(ctx context.Context, handles Handles) error
      Observe(ctx context.Context, handles Handles) (State, error)
      Capabilities() []string
  }
  ```
- **OPI shim interface:**
  ```go
  type OPIClient interface {
      ApplyEVPN(ctx context.Context, req *opi.EVPNRequest) (*opi.EVPNHandle, error)
      // ... per-OPI-service methods
  }
  ```
- Shared scaffolding: IR Watcher, Signature Verifier, Local Store (BoltDB), Reconciler, Capability Publisher, Telemetry Exporter, Status Reporter, Hitless Upgrade Controller.

### Subsystem 7/8/9 — Vendor Agents
**Depend on:** Subsystem 6 (Translator interface), Subsystem 5 (attestor plugin).
**Exposes:** a deployable DPU agent binary per vendor. Same external behavior; different internals.

### Subsystem 10 — Telemetry Normalization
**Depends on:** Subsystem 6 (agent emits raw vendor counters).
**Exposes:**
- Shared schema for normalized metrics (OTel attribute conventions).
- Per-vendor mapping table (vendor counter → normalized metric).
- Used by vendor agents to emit, platform-side OTel collector to ingest.

### Subsystem 11 — HIL + Conformance
**Depends on:** Subsystem 6 + at least one vendor agent (7, 8, or 9).
**Exposes:**
- **Vendor Conformance Suite:** a test binary that any vendor agent must pass. Behavioral — "when given IR X, observable outcome Y in the dataplane."
- HIL automation: lab rack wiring, TRex harness, chaos scripts.

---

## Recommended Build Order

### Phase 1 — Foundation (serial)
1. **Subsystem 1** — IR & CRD Foundation. *Nothing moves without this.*

### Phase 2 — Control plane (parallelizable after 1 lands)
2. **Subsystem 2** — Intent Compiler
3. **Subsystem 3** — Scheduler
4. **Subsystem 4** — Status Aggregator

Ship all three against kind with **a fake IRObject-status writer** standing in for agents. At the end of Phase 2, you can create an Intent, see it compile, schedule, and status-aggregate, without any real DPU.

### Phase 3 — Agent infrastructure (partially parallelizable with Phase 2)
5. **Subsystem 5** — Attestation Service. Can start after Subsystem 1 ships the `SigningKeyBundle` type.
6. **Subsystem 6** — Agent Core Library. Can start after Subsystem 1 ships IR types.

### Phase 4 — Vendor agents (parallel; pick lead vendor first)
7. **Subsystem 7** — BlueField Agent (recommended lead: most mature SDK).
8. **Subsystem 8** — Intel IPU Agent.
9. **Subsystem 9** — Xsight Agent.

### Phase 5 — Cross-cutting
10. **Subsystem 10** — Telemetry Normalization. Can start in parallel with Phase 4; finalized once at least one vendor agent emits real counters.
11. **Subsystem 11** — HIL + Conformance. Starts once Subsystem 6 + one vendor agent are green in kind.

---

## Parallelization Opportunities

| Window | Parallel work |
|---|---|
| After Subsystem 1 | 2, 3, 4, 6 can all start (4 streams) |
| After Subsystems 5 + 6 | 7, 8, 9 can all start (3 streams) |
| Throughout | 10 evolves continuously; 11 evolves with (6) and first vendor agent |

Peak concurrency is 4 streams after Phase 1, dropping to 3 through the vendor-agent phase. This is the right shape for a ~6-engineer team.

---

## Risks Not Yet Addressed

From R2 §15, these are not resolved by any single subsystem plan; they require cross-cutting work that happens alongside:

- **SDK fakes become their own project** (noted R2 §13). Pre-work should start during Subsystem 1 — at least the `fake-doca` stub, because Subsystem 7 needs it for unit tests.
- **DPU ARM core perf budget** (R2 §15). Perf profiling is a task in Subsystem 6's plan (not 7/8/9 — the budget is shared).
- **Vendor attestation RoT maturity varies** (R2 §15). A per-vendor spike happens before each vendor agent plan is written, not at roadmap time.

---

## What Gets Written Next

**Subsystem 1 TDD plan** at `docs/superpowers/plans/2026-04-15-subsystem-1-ir-crd-foundation.md`.

Subsystems 2–11 each get their plan written when their predecessors ship. Each plan references this roadmap for contracts and monorepo layout — neither shifts per-subsystem.

## Revision Policy

- Monorepo layout and inter-subsystem contracts are **locked** once Subsystem 1 ships its first end-to-end test. Changes after that require explicit revision-log entries here.
- Subsystem sizing estimates are advisory; actuals replace them as work lands.
- If a downstream subsystem cannot meet its contract without a breaking change to an upstream one, treat it as a spec issue — revise R2 spec first, then this roadmap, then the affected plans.
