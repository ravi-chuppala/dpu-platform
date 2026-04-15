# Subsystem 1 — IR & CRD Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lay the schema + signing + validation foundation every other subsystem depends on: all IR/tenant/platform CRD types, controller-gen tooling, a KMS abstraction with a working local-dev ed25519 signer, and validating + signing admission webhooks, proven end-to-end against a kind cluster.

**Architecture:** kubebuilder-style monorepo. Two API groups (`ir.dpu.platform/v1`, `tenant.dpu.platform/v1`). Webhooks deployed as a single binary (`cmd/admission-webhook`). KMS hidden behind a Go interface so cloud KMS can swap in later without touching callers. Signing uses ed25519 with N-of-M active keys (R2 §8 key rotation).

**Tech Stack:** Go 1.22, kubebuilder v3, controller-runtime v0.17, controller-gen v0.14, ed25519 (std lib `crypto/ed25519`), Kind v0.22 for integration, `go test` for unit + integration.

**Planning notes:**
- CRD-type tasks use a lighter rhythm: *write type → run `make generate manifests` → inspect output → commit*. Empty structs don't benefit from unit tests.
- Logic tasks (KMS, canonicalization, validators, signing mutator) use full TDD: *write failing test → run → see fail → write impl → run → see pass → commit*.
- Every task commits. Small, reviewable diffs. No batching.

---

## Task 1: Initialize Go module and Makefile

**Files:**
- Create: `go.mod`
- Create: `Makefile`
- Create: `tools/tools.go`
- Create: `.gitignore`

- [ ] **Step 1: Initialize module**

Run: `cd /home/ravi/DPU-feature-comparison && go mod init github.com/dpu-platform/platform`

Expected: creates `go.mod` with module path and `go 1.22`.

- [ ] **Step 2: Add tools.go for build-time tool imports**

Create `tools/tools.go`:

```go
//go:build tools
// +build tools

package tools

import (
	_ "sigs.k8s.io/controller-tools/cmd/controller-gen"
)
```

Run: `go mod tidy`

Expected: `controller-gen` added to `go.sum`.

- [ ] **Step 3: Write Makefile**

Create `Makefile`:

```makefile
SHELL := /bin/bash
GO ?= go
CONTROLLER_GEN ?= $(GO) run sigs.k8s.io/controller-tools/cmd/controller-gen

.PHONY: generate
generate:
	$(CONTROLLER_GEN) object paths="./api/..."

.PHONY: manifests
manifests:
	$(CONTROLLER_GEN) crd paths="./api/..." output:crd:artifacts:config=config/crd/bases

.PHONY: test
test:
	$(GO) test ./...

.PHONY: fmt
fmt:
	$(GO) fmt ./...

.PHONY: vet
vet:
	$(GO) vet ./...

.PHONY: build
build:
	$(GO) build -o bin/admission-webhook ./cmd/admission-webhook
```

- [ ] **Step 4: Add .gitignore**

Create `.gitignore`:

```
bin/
*.test
coverage.out
.idea/
.vscode/
```

- [ ] **Step 5: Verify it builds (no code yet, expect no-op)**

Run: `make fmt vet`

Expected: exits 0.

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum tools/tools.go Makefile .gitignore
git commit -m "chore: initialize Go module and build tooling"
```

---

## Task 2: Add controller-runtime dependency and kubebuilder API skeleton

**Files:**
- Modify: `go.mod`
- Create: `api/ir/v1/groupversion_info.go`
- Create: `api/tenant/v1/groupversion_info.go`

- [ ] **Step 1: Add controller-runtime**

Run: `go get sigs.k8s.io/controller-runtime@v0.17.3`
Run: `go mod tidy`

Expected: `controller-runtime` and `k8s.io/api`, `k8s.io/apimachinery` pulled in.

- [ ] **Step 2: Create IR API group registration**

Create `api/ir/v1/groupversion_info.go`:

```go
// Package v1 contains the v1 API schema for the DPU platform IR.
// +kubebuilder:object:generate=true
// +groupName=ir.dpu.platform
package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	GroupVersion  = schema.GroupVersion{Group: "ir.dpu.platform", Version: "v1"}
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}
	AddToScheme   = SchemeBuilder.AddToScheme
)
```

- [ ] **Step 3: Create tenant API group registration**

Create `api/tenant/v1/groupversion_info.go`:

```go
// Package v1 contains the v1 API schema for tenant-facing DPU intents.
// +kubebuilder:object:generate=true
// +groupName=tenant.dpu.platform
package v1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	GroupVersion  = schema.GroupVersion{Group: "tenant.dpu.platform", Version: "v1"}
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}
	AddToScheme   = SchemeBuilder.AddToScheme
)
```

- [ ] **Step 4: Verify compiles**

Run: `go build ./...`

Expected: exits 0.

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum api/
git commit -m "feat(api): register ir and tenant API groups"
```

---

## Task 3: IR common envelope type

**Files:**
- Create: `api/ir/v1/common_types.go`

- [ ] **Step 1: Write the common envelope types**

Create `api/ir/v1/common_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Phase is the lifecycle state of an IR object.
type Phase string

const (
	PhasePending       Phase = "Pending"
	PhaseScheduled     Phase = "Scheduled"
	PhaseApplied       Phase = "Applied"
	PhaseDegraded      Phase = "Degraded"
	PhaseFailed        Phase = "Failed"
	PhaseStale         Phase = "Stale"
	PhaseUnschedulable Phase = "Unschedulable"
)

// Requirements declares what a DPU must support to host this IR object.
type Requirements struct {
	// Features is a set of required capability names (e.g., "vxlan", "stateful-fw").
	// +kubebuilder:validation:MinItems=1
	Features []string `json:"features"`

	// Scale declares numeric scale demands (e.g., "vnics": 8, "flows": 10000).
	// +optional
	Scale map[string]int64 `json:"scale,omitempty"`
}

// Signature is a detached ed25519 signature over the canonicalized IR spec.
type Signature struct {
	// KeyID identifies which public key in the SigningKeyBundle verifies this signature.
	KeyID string `json:"keyID"`

	// Value is the base64-encoded signature bytes.
	Value string `json:"value"`
}

// IRObjectSpec is the common envelope every IR kind embeds.
type IRObjectSpec struct {
	// TenantID is a first-class field; translators map it to HW isolation primitives.
	// +kubebuilder:validation:MinLength=1
	TenantID string `json:"tenantID"`

	// Requirements scheduler uses to pick a DPU.
	Requirements Requirements `json:"requirements"`

	// BoundDPU is set by the Placement Scheduler. Empty string until bound.
	// +optional
	BoundDPU string `json:"boundDPU,omitempty"`

	// Signature is added by the IR Signer admission webhook.
	// +optional
	Signature *Signature `json:"signature,omitempty"`
}

// IRObjectStatus is the common status every IR kind embeds.
type IRObjectStatus struct {
	// +optional
	Phase Phase `json:"phase,omitempty"`

	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// VendorHandles is opaque per-vendor state; agent reads on reconcile.
	// +optional
	VendorHandles map[string]string `json:"vendorHandles,omitempty"`

	// OPIHandles is set when the agent used the OPI path.
	// +optional
	OPIHandles map[string]string `json:"opiHandles,omitempty"`
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./api/...`

Expected: exits 0.

- [ ] **Step 3: Commit**

```bash
git add api/ir/v1/common_types.go
git commit -m "feat(api): add IR common envelope types"
```

---

## Task 4: VNIC type

**Files:**
- Create: `api/ir/v1/vnic_types.go`

- [ ] **Step 1: Write the VNIC type**

Create `api/ir/v1/vnic_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// VNICSpec declares a logical NIC on a DPU.
type VNICSpec struct {
	IRObjectSpec `json:",inline"`

	// MACAddress for the VNIC (RFC 7042 format).
	// +kubebuilder:validation:Pattern=`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`
	MACAddress string `json:"macAddress"`

	// AttachPoint is the DPU-side attach (SF ID, VF index, representor port).
	AttachPoint string `json:"attachPoint"`

	// VLAN is the 802.1Q tag; 0 means untagged.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=4094
	VLAN int32 `json:"vlan,omitempty"`

	// MTU in bytes.
	// +kubebuilder:validation:Minimum=68
	// +kubebuilder:validation:Maximum=9216
	MTU int32 `json:"mtu,omitempty"`

	// QoSClass names a class defined by the platform.
	// +optional
	QoSClass string `json:"qosClass,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Tenant",type=string,JSONPath=`.spec.tenantID`
// +kubebuilder:printcolumn:name="Bound DPU",type=string,JSONPath=`.spec.boundDPU`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
type VNIC struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VNICSpec       `json:"spec,omitempty"`
	Status IRObjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type VNICList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VNIC `json:"items"`
}

func init() {
	SchemeBuilder.Register(&VNIC{}, &VNICList{})
}
```

- [ ] **Step 2: Generate deepcopy + CRD manifest**

Run: `make generate manifests`

Expected: creates `api/ir/v1/zz_generated.deepcopy.go` and `config/crd/bases/ir.dpu.platform_vnics.yaml`.

- [ ] **Step 3: Inspect generated CRD**

Run: `cat config/crd/bases/ir.dpu.platform_vnics.yaml | head -40`

Expected: contains `kind: CustomResourceDefinition`, `group: ir.dpu.platform`, `names.kind: VNIC`, printer columns for Tenant / Bound DPU / Phase.

- [ ] **Step 4: Compile**

Run: `go build ./...`

Expected: exits 0.

- [ ] **Step 5: Commit**

```bash
git add api/ir/v1/vnic_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add VNIC IR kind"
```

---

## Task 5: L2Domain type

**Files:**
- Create: `api/ir/v1/l2domain_types.go`

- [ ] **Step 1: Write the L2Domain type**

Create `api/ir/v1/l2domain_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// L2DomainSpec is a broadcast domain.
type L2DomainSpec struct {
	IRObjectSpec `json:",inline"`

	// VNI is the VXLAN/Geneve Virtual Network Identifier.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=16777215
	VNI int32 `json:"vni"`

	// MemberVNICs is the list of VNIC names in this domain.
	// +kubebuilder:validation:MinItems=1
	MemberVNICs []string `json:"memberVNICs"`

	// FloodBehavior: one of "learn", "broadcast", "unicast-only".
	// +kubebuilder:validation:Enum=learn;broadcast;unicast-only
	FloodBehavior string `json:"floodBehavior"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type L2Domain struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   L2DomainSpec   `json:"spec,omitempty"`
	Status IRObjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type L2DomainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []L2Domain `json:"items"`
}

func init() {
	SchemeBuilder.Register(&L2Domain{}, &L2DomainList{})
}
```

- [ ] **Step 2: Regenerate**

Run: `make generate manifests`

Expected: adds `ir.dpu.platform_l2domains.yaml`; updates `zz_generated.deepcopy.go`.

- [ ] **Step 3: Compile**

Run: `go build ./...`

Expected: exits 0.

- [ ] **Step 4: Commit**

```bash
git add api/ir/v1/l2domain_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add L2Domain IR kind"
```

---

## Task 6: L3Router + RouteTable + Encapsulation types

**Files:**
- Create: `api/ir/v1/l3router_types.go`
- Create: `api/ir/v1/routetable_types.go`
- Create: `api/ir/v1/encapsulation_types.go`

- [ ] **Step 1: L3Router**

Create `api/ir/v1/l3router_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type L3RouterSpec struct {
	IRObjectSpec `json:",inline"`

	// VRF identifier.
	VRF string `json:"vrf"`

	// MemberL2Domains this router serves.
	// +kubebuilder:validation:MinItems=1
	MemberL2Domains []string `json:"memberL2Domains"`

	// RouteTable references by name.
	RouteTable string `json:"routeTable"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type L3Router struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              L3RouterSpec   `json:"spec,omitempty"`
	Status            IRObjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type L3RouterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []L3Router `json:"items"`
}

func init() { SchemeBuilder.Register(&L3Router{}, &L3RouterList{}) }
```

- [ ] **Step 2: RouteTable**

Create `api/ir/v1/routetable_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type RouteEntry struct {
	// Prefix in CIDR notation.
	// +kubebuilder:validation:Pattern=`^([0-9]{1,3}\.){3}[0-9]{1,3}/[0-9]{1,2}$|^[0-9a-fA-F:]+/[0-9]{1,3}$`
	Prefix string `json:"prefix"`

	// NextHop IP address.
	NextHop string `json:"nextHop"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=255
	Priority int32 `json:"priority,omitempty"`
}

type RouteTableSpec struct {
	IRObjectSpec `json:",inline"`

	// +kubebuilder:validation:MinItems=1
	Routes []RouteEntry `json:"routes"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type RouteTable struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              RouteTableSpec `json:"spec,omitempty"`
	Status            IRObjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type RouteTableList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RouteTable `json:"items"`
}

func init() { SchemeBuilder.Register(&RouteTable{}, &RouteTableList{}) }
```

- [ ] **Step 3: Encapsulation**

Create `api/ir/v1/encapsulation_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type EncapsulationSpec struct {
	IRObjectSpec `json:",inline"`

	// +kubebuilder:validation:Enum=vxlan;geneve
	Type string `json:"type"`

	// VTEP IP address on the underlay.
	VTEP string `json:"vtep"`

	// UnderlayEndpoint is the peer VTEP.
	UnderlayEndpoint string `json:"underlayEndpoint"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type Encapsulation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              EncapsulationSpec `json:"spec,omitempty"`
	Status            IRObjectStatus    `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type EncapsulationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Encapsulation `json:"items"`
}

func init() { SchemeBuilder.Register(&Encapsulation{}, &EncapsulationList{}) }
```

- [ ] **Step 4: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: CRD YAMLs created for all three; compile exits 0.

- [ ] **Step 5: Commit**

```bash
git add api/ir/v1/l3router_types.go api/ir/v1/routetable_types.go api/ir/v1/encapsulation_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add L3Router, RouteTable, Encapsulation IR kinds"
```

---

## Task 7: FirewallPolicy + FirewallBinding types

**Files:**
- Create: `api/ir/v1/firewallpolicy_types.go`
- Create: `api/ir/v1/firewallbinding_types.go`

- [ ] **Step 1: FirewallPolicy**

Create `api/ir/v1/firewallpolicy_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type FirewallRule struct {
	// +kubebuilder:validation:Minimum=1
	Priority int32 `json:"priority"`

	// +kubebuilder:validation:Enum=tcp;udp;icmp;any
	Protocol string `json:"protocol"`

	SourceCIDR      string `json:"sourceCIDR,omitempty"`
	DestinationCIDR string `json:"destinationCIDR,omitempty"`
	SourcePort      string `json:"sourcePort,omitempty"`
	DestinationPort string `json:"destinationPort,omitempty"`

	// +kubebuilder:validation:Enum=allow;deny;log
	Action string `json:"action"`
}

type FirewallPolicySpec struct {
	IRObjectSpec `json:",inline"`

	// +kubebuilder:validation:MinItems=1
	Rules []FirewallRule `json:"rules"`

	Stateful bool `json:"stateful"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type FirewallPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              FirewallPolicySpec `json:"spec,omitempty"`
	Status            IRObjectStatus     `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type FirewallPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FirewallPolicy `json:"items"`
}

func init() { SchemeBuilder.Register(&FirewallPolicy{}, &FirewallPolicyList{}) }
```

- [ ] **Step 2: FirewallBinding**

Create `api/ir/v1/firewallbinding_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type FirewallBindingSpec struct {
	IRObjectSpec `json:",inline"`

	// PolicyRef is a FirewallPolicy by name.
	PolicyRef string `json:"policyRef"`

	// TargetKind is "VNIC" or "L2Domain".
	// +kubebuilder:validation:Enum=VNIC;L2Domain
	TargetKind string `json:"targetKind"`

	TargetRef string `json:"targetRef"`

	// +kubebuilder:validation:Enum=ingress;egress;both
	Direction string `json:"direction"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type FirewallBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              FirewallBindingSpec `json:"spec,omitempty"`
	Status            IRObjectStatus      `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type FirewallBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FirewallBinding `json:"items"`
}

func init() { SchemeBuilder.Register(&FirewallBinding{}, &FirewallBindingList{}) }
```

- [ ] **Step 3: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: both CRDs emitted; compile exits 0.

- [ ] **Step 4: Commit**

```bash
git add api/ir/v1/firewallpolicy_types.go api/ir/v1/firewallbinding_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add FirewallPolicy and FirewallBinding IR kinds"
```

---

## Task 8: IPsecTunnel + MACsecLink types

**Files:**
- Create: `api/ir/v1/ipsectunnel_types.go`
- Create: `api/ir/v1/macseclink_types.go`

- [ ] **Step 1: IPsecTunnel**

Create `api/ir/v1/ipsectunnel_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type IPsecSA struct {
	// +kubebuilder:validation:Enum=aes-gcm-128;aes-gcm-256;chacha20-poly1305
	Cipher string `json:"cipher"`

	// KeyRef names a secret in KMS.
	KeyRef string `json:"keyRef"`

	// +kubebuilder:validation:Minimum=1
	SPI int64 `json:"spi"`
}

type IPsecTunnelSpec struct {
	IRObjectSpec `json:",inline"`

	LocalEndpoint  string  `json:"localEndpoint"`
	RemoteEndpoint string  `json:"remoteEndpoint"`
	Inbound        IPsecSA `json:"inbound"`
	Outbound       IPsecSA `json:"outbound"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type IPsecTunnel struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              IPsecTunnelSpec `json:"spec,omitempty"`
	Status            IRObjectStatus  `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type IPsecTunnelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IPsecTunnel `json:"items"`
}

func init() { SchemeBuilder.Register(&IPsecTunnel{}, &IPsecTunnelList{}) }
```

- [ ] **Step 2: MACsecLink**

Create `api/ir/v1/macseclink_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type MACsecLinkSpec struct {
	IRObjectSpec `json:",inline"`

	// AttachVNIC names the VNIC to apply MACsec to.
	AttachVNIC string `json:"attachVNIC"`

	// +kubebuilder:validation:Enum=gcm-aes-128;gcm-aes-256;gcm-aes-xpn-128;gcm-aes-xpn-256
	CipherSuite string `json:"cipherSuite"`

	// CAKRef names the Connectivity Association Key secret in KMS.
	CAKRef string `json:"cakRef"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type MACsecLink struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              MACsecLinkSpec `json:"spec,omitempty"`
	Status            IRObjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type MACsecLinkList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MACsecLink `json:"items"`
}

func init() { SchemeBuilder.Register(&MACsecLink{}, &MACsecLinkList{}) }
```

- [ ] **Step 3: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: compile exits 0.

- [ ] **Step 4: Commit**

```bash
git add api/ir/v1/ipsectunnel_types.go api/ir/v1/macseclink_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add IPsecTunnel and MACsecLink IR kinds"
```

---

## Task 9: DPUCapability type

**Files:**
- Create: `api/ir/v1/dpucapability_types.go`

- [ ] **Step 1: Write DPUCapability**

Create `api/ir/v1/dpucapability_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type AttestationInfo struct {
	SPIFFEID string `json:"spiffeID"`
}

type DPUCapabilitySpec struct {
	// +kubebuilder:validation:Enum=bluefield;intel-ipu;xsight
	Vendor string `json:"vendor"`

	Model string `json:"model"`

	// +kubebuilder:validation:MinItems=1
	Features []string `json:"features"`

	Scale map[string]int64 `json:"scale,omitempty"`

	Firmware string `json:"firmware,omitempty"`

	Host string `json:"host"`

	// Shard names the control-plane shard owning this DPU.
	Shard string `json:"shard"`

	// Maintenance true = scheduler avoids this DPU.
	// +optional
	Maintenance bool `json:"maintenance,omitempty"`

	Attestation AttestationInfo `json:"attestation"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Vendor",type=string,JSONPath=`.spec.vendor`
// +kubebuilder:printcolumn:name="Model",type=string,JSONPath=`.spec.model`
// +kubebuilder:printcolumn:name="Host",type=string,JSONPath=`.spec.host`
// +kubebuilder:printcolumn:name="Shard",type=string,JSONPath=`.spec.shard`
type DPUCapability struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DPUCapabilitySpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true
type DPUCapabilityList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DPUCapability `json:"items"`
}

func init() { SchemeBuilder.Register(&DPUCapability{}, &DPUCapabilityList{}) }
```

- [ ] **Step 2: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: exits 0.

- [ ] **Step 3: Commit**

```bash
git add api/ir/v1/dpucapability_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add DPUCapability type"
```

---

## Task 10: SigningKeyBundle type

**Files:**
- Create: `api/ir/v1/signingkeybundle_types.go`

- [ ] **Step 1: Write SigningKeyBundle**

Create `api/ir/v1/signingkeybundle_types.go`:

```go
package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type SigningKey struct {
	// KeyID uniquely identifies this key in the bundle.
	// +kubebuilder:validation:MinLength=1
	KeyID string `json:"keyID"`

	// PublicKey is the base64-encoded ed25519 public key (32 bytes).
	PublicKey string `json:"publicKey"`

	// NotBefore is the UTC time from which this key is trusted.
	NotBefore metav1.Time `json:"notBefore"`

	// NotAfter is the UTC time after which this key is no longer trusted.
	// +optional
	NotAfter *metav1.Time `json:"notAfter,omitempty"`
}

type SigningKeyBundleSpec struct {
	// ActiveKeyID is the key currently used to sign new IR.
	ActiveKeyID string `json:"activeKeyID"`

	// Keys are all publicly trusted keys (N-of-M during rotation; min 1).
	// +kubebuilder:validation:MinItems=1
	Keys []SigningKey `json:"keys"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Active",type=string,JSONPath=`.spec.activeKeyID`
type SigningKeyBundle struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SigningKeyBundleSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true
type SigningKeyBundleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SigningKeyBundle `json:"items"`
}

func init() { SchemeBuilder.Register(&SigningKeyBundle{}, &SigningKeyBundleList{}) }
```

- [ ] **Step 2: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: exits 0.

- [ ] **Step 3: Commit**

```bash
git add api/ir/v1/signingkeybundle_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add SigningKeyBundle type"
```

---

## Task 11: SKUCatalog type

**Files:**
- Create: `api/ir/v1/skucatalog_types.go`

- [ ] **Step 1: Write SKUCatalog**

Create `api/ir/v1/skucatalog_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

type SKUEntry struct {
	// Name is the tenant-visible SKU (e.g., "network-std").
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// RequiredFeatures capability names a DPU must have to host this SKU.
	// +kubebuilder:validation:MinItems=1
	RequiredFeatures []string `json:"requiredFeatures"`

	// ParameterSchema is a JSONSchema describing accepted tenant parameters.
	ParameterSchema apiextv1.JSONSchemaProps `json:"parameterSchema"`

	// RecipeRef names the compiler recipe for this SKU (version + module path).
	RecipeRef string `json:"recipeRef"`
}

type SKUCatalogSpec struct {
	// +kubebuilder:validation:MinItems=1
	SKUs []SKUEntry `json:"skus"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
type SKUCatalog struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SKUCatalogSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true
type SKUCatalogList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SKUCatalog `json:"items"`
}

func init() { SchemeBuilder.Register(&SKUCatalog{}, &SKUCatalogList{}) }
```

- [ ] **Step 2: Add apiextensions dependency**

Run: `go get k8s.io/apiextensions-apiserver@v0.29.3 && go mod tidy`

Expected: pulled in.

- [ ] **Step 3: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: exits 0.

- [ ] **Step 4: Commit**

```bash
git add api/ir/v1/skucatalog_types.go api/ir/v1/zz_generated.deepcopy.go config/crd/bases/ go.mod go.sum
git commit -m "feat(api): add SKUCatalog type"
```

---

## Task 12: NetworkIntent tenant type

**Files:**
- Create: `api/tenant/v1/networkintent_types.go`

- [ ] **Step 1: Write NetworkIntent**

Create `api/tenant/v1/networkintent_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

type NetworkIntentSpec struct {
	// SKU names a SKU in the SKUCatalog (e.g., "network-std").
	// +kubebuilder:validation:MinLength=1
	SKU string `json:"sku"`

	// Region scopes the intent to one regional shard.
	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	// Parameters validated against the SKU's parameter schema at admission.
	Parameters *apiextv1.JSON `json:"parameters,omitempty"`
}

type NetworkIntentStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`

	// +optional
	Reason string `json:"reason,omitempty"`

	// ObservedIRObjects lists the IR objects emitted for this intent.
	// +optional
	ObservedIRObjects []string `json:"observedIRObjects,omitempty"`

	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="SKU",type=string,JSONPath=`.spec.sku`
// +kubebuilder:printcolumn:name="Region",type=string,JSONPath=`.spec.region`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
type NetworkIntent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              NetworkIntentSpec   `json:"spec,omitempty"`
	Status            NetworkIntentStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type NetworkIntentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NetworkIntent `json:"items"`
}

func init() { SchemeBuilder.Register(&NetworkIntent{}, &NetworkIntentList{}) }
```

- [ ] **Step 2: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: exits 0.

- [ ] **Step 3: Commit**

```bash
git add api/tenant/v1/networkintent_types.go api/tenant/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add NetworkIntent tenant type"
```

---

## Task 13: SecurityIntent tenant type

**Files:**
- Create: `api/tenant/v1/securityintent_types.go`

- [ ] **Step 1: Write SecurityIntent**

Create `api/tenant/v1/securityintent_types.go`:

```go
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

type SecurityIntentSpec struct {
	// +kubebuilder:validation:MinLength=1
	SKU string `json:"sku"`

	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	Parameters *apiextv1.JSON `json:"parameters,omitempty"`
}

type SecurityIntentStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// +optional
	Reason string `json:"reason,omitempty"`
	// +optional
	ObservedIRObjects []string `json:"observedIRObjects,omitempty"`
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="SKU",type=string,JSONPath=`.spec.sku`
// +kubebuilder:printcolumn:name="Region",type=string,JSONPath=`.spec.region`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
type SecurityIntent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SecurityIntentSpec   `json:"spec,omitempty"`
	Status            SecurityIntentStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type SecurityIntentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SecurityIntent `json:"items"`
}

func init() { SchemeBuilder.Register(&SecurityIntent{}, &SecurityIntentList{}) }
```

- [ ] **Step 2: Regenerate + compile**

Run: `make generate manifests && go build ./...`

Expected: exits 0.

- [ ] **Step 3: Commit**

```bash
git add api/tenant/v1/securityintent_types.go api/tenant/v1/zz_generated.deepcopy.go config/crd/bases/
git commit -m "feat(api): add SecurityIntent tenant type"
```

---

## Task 14: KMS Signer interface and in-memory test double

**Files:**
- Create: `internal/kms/kms.go`
- Create: `internal/kms/memory/memory.go`
- Create: `internal/kms/memory/memory_test.go`

- [ ] **Step 1: Define the interface**

Create `internal/kms/kms.go`:

```go
// Package kms defines the signing abstraction used by the IR Signer admission webhook.
// The interface is deliberately small so cloud KMS (AWS, GCP, Vault, etc.) can be
// dropped in without touching callers.
package kms

import (
	"context"
	"crypto/ed25519"
	"errors"
)

var (
	ErrKeyNotFound    = errors.New("kms: key not found")
	ErrKeyNotActive   = errors.New("kms: key is not active")
	ErrNoActiveKey    = errors.New("kms: no active key")
)

// Signer signs IR payloads and exposes public-key material for verification.
type Signer interface {
	// Sign signs data with the named key. Returns ErrKeyNotFound if the key
	// does not exist, ErrKeyNotActive if the key is no longer signing-eligible.
	Sign(ctx context.Context, keyID string, data []byte) ([]byte, error)

	// ActiveKeyID returns the current signing key ID.
	ActiveKeyID(ctx context.Context) (string, error)

	// ActiveKeyIDs returns all currently trusted key IDs (N-of-M during rotation).
	// Agents verify signatures against this set.
	ActiveKeyIDs(ctx context.Context) ([]string, error)

	// PublicKey returns the public key for a given key ID.
	PublicKey(ctx context.Context, keyID string) (ed25519.PublicKey, error)
}
```

- [ ] **Step 2: Write failing tests for in-memory impl**

Create `internal/kms/memory/memory_test.go`:

```go
package memory_test

import (
	"context"
	"crypto/ed25519"
	"errors"
	"testing"

	"github.com/dpu-platform/platform/internal/kms"
	"github.com/dpu-platform/platform/internal/kms/memory"
)

func TestSignAndVerifyWithActiveKey(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	keyID, err := s.ActiveKeyID(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyID: %v", err)
	}
	if keyID == "" {
		t.Fatalf("expected non-empty active key ID")
	}

	data := []byte("hello-ir")
	sig, err := s.Sign(ctx, keyID, data)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	pub, err := s.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}
	if !ed25519.Verify(pub, data, sig) {
		t.Fatalf("signature did not verify")
	}
}

func TestSignUnknownKeyReturnsErrKeyNotFound(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	_, err = s.Sign(ctx, "no-such-key", []byte("x"))
	if !errors.Is(err, kms.ErrKeyNotFound) {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestActiveKeyIDsIncludesAllTrusted(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	ids, err := s.ActiveKeyIDs(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyIDs: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 keys, got %v", ids)
	}
}

// R2 §8 N-of-M rotation: signature made with old active key must still verify
// while the old key remains in the trusted set.
func TestSignatureVerifiesAfterActiveKeyRotation(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	oldID, _ := s.ActiveKeyID(ctx)
	data := []byte("ir-payload")
	sig, err := s.Sign(ctx, oldID, data)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	if err := s.SetActive("dev-key-2"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	newID, _ := s.ActiveKeyID(ctx)
	if newID == oldID {
		t.Fatalf("active key did not rotate")
	}

	// Old signature MUST still verify via the still-trusted old public key.
	pub, err := s.PublicKey(ctx, oldID)
	if err != nil {
		t.Fatalf("PublicKey old: %v", err)
	}
	if !ed25519.Verify(pub, data, sig) {
		t.Fatalf("post-rotation: old signature no longer verifies against old pubkey")
	}
}

// R2 §8: once a key is removed from the trust bundle, its signatures stop verifying.
func TestSignatureRejectedAfterKeyRemoval(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	if err := s.AddKey("dev-key-2"); err != nil {
		t.Fatalf("AddKey: %v", err)
	}
	_ = s.SetActive("dev-key-2")

	if err := s.RemoveKey("dev-key-1"); err != nil {
		t.Fatalf("RemoveKey: %v", err)
	}
	if _, err := s.PublicKey(ctx, "dev-key-1"); !errors.Is(err, kms.ErrKeyNotFound) {
		t.Fatalf("expected removed key to be unknown, got %v", err)
	}
}
```

Note: `RemoveKey` is added as part of the Signer implementation below (R2 §8 rotation requires a way to retire keys).

- [ ] **Step 3: Run tests to confirm failure**

Run: `go test ./internal/kms/...`

Expected: FAIL — `memory` package does not exist.

- [ ] **Step 4: Implement in-memory Signer**

Create `internal/kms/memory/memory.go`:

```go
// Package memory provides an in-memory ed25519 Signer for tests and local dev.
package memory

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"sync"

	"github.com/dpu-platform/platform/internal/kms"
)

type keyPair struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

type Signer struct {
	mu        sync.RWMutex
	keys      map[string]keyPair
	activeID  string
}

// New creates a Signer pre-populated with one freshly-generated active key.
func New() (*Signer, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("memory kms: generate key: %w", err)
	}
	const id = "dev-key-1"
	return &Signer{
		keys:     map[string]keyPair{id: {pub: pub, priv: priv}},
		activeID: id,
	}, nil
}

// AddKey generates and registers an additional key; returns its ID.
func (s *Signer) AddKey(id string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[id] = keyPair{pub: pub, priv: priv}
	return nil
}

// SetActive changes the active signing key ID. The previous key remains trusted.
func (s *Signer) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return kms.ErrKeyNotFound
	}
	s.activeID = id
	return nil
}

// RemoveKey retires a key from the trusted set. Refuses to remove the active key.
func (s *Signer) RemoveKey(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.keys[id]; !ok {
		return kms.ErrKeyNotFound
	}
	if id == s.activeID {
		return fmt.Errorf("memory kms: cannot remove active key %q", id)
	}
	delete(s.keys, id)
	return nil
}

func (s *Signer) Sign(_ context.Context, keyID string, data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return ed25519.Sign(kp.priv, data), nil
}

func (s *Signer) ActiveKeyID(_ context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activeID == "" {
		return "", kms.ErrNoActiveKey
	}
	return s.activeID, nil
}

func (s *Signer) ActiveKeyIDs(_ context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.keys))
	for id := range s.keys {
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Signer) PublicKey(_ context.Context, keyID string) (ed25519.PublicKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return kp.pub, nil
}
```

- [ ] **Step 5: Run tests to confirm pass**

Run: `go test ./internal/kms/...`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/kms/
git commit -m "feat(kms): add Signer interface and in-memory ed25519 implementation"
```

---

## Task 15: Local-dev Signer backed by disk

**Files:**
- Create: `internal/kms/localdev/localdev.go`
- Create: `internal/kms/localdev/localdev_test.go`

- [ ] **Step 1: Write failing test for disk-backed signer**

Create `internal/kms/localdev/localdev_test.go`:

```go
package localdev_test

import (
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"

	"github.com/dpu-platform/platform/internal/kms/localdev"
)

func TestDiskSignerPersistsKeyAcrossLoad(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	s1, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("Open first time: %v", err)
	}
	keyID, err := s1.ActiveKeyID(ctx)
	if err != nil {
		t.Fatalf("ActiveKeyID: %v", err)
	}
	pub1, err := s1.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey: %v", err)
	}

	s2, err := localdev.Open(dir)
	if err != nil {
		t.Fatalf("Open second time: %v", err)
	}
	pub2, err := s2.PublicKey(ctx, keyID)
	if err != nil {
		t.Fatalf("PublicKey second: %v", err)
	}
	if !ed25519Equal(pub1, pub2) {
		t.Fatalf("pubkey changed across Open: %x vs %x", pub1, pub2)
	}

	// Verify file exists on disk.
	if _, err := os.Stat(filepath.Join(dir, "dev-key-1.pem")); err != nil {
		t.Fatalf("expected key file on disk: %v", err)
	}
}

func ed25519Equal(a, b ed25519.PublicKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
```

- [ ] **Step 2: Run test to see it fail**

Run: `go test ./internal/kms/localdev/...`

Expected: FAIL — package does not exist.

- [ ] **Step 3: Implement the disk-backed signer**

Create `internal/kms/localdev/localdev.go`:

```go
// Package localdev provides a disk-backed ed25519 Signer for development.
// Keys are stored as PEM files in a directory; never use in production.
package localdev

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/dpu-platform/platform/internal/kms"
)

type keyPair struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

type Signer struct {
	mu       sync.RWMutex
	dir      string
	keys     map[string]keyPair
	activeID string
}

// Open loads all key files from dir. If no keys exist, a bootstrap key is created.
func Open(dir string) (*Signer, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("localdev: mkdir: %w", err)
	}
	s := &Signer{dir: dir, keys: map[string]keyPair{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("localdev: read dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".pem") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".pem")
		if err := s.loadKey(id); err != nil {
			return nil, err
		}
	}
	if len(s.keys) == 0 {
		if err := s.generateKey("dev-key-1"); err != nil {
			return nil, err
		}
		s.activeID = "dev-key-1"
	} else if s.activeID == "" {
		for id := range s.keys {
			s.activeID = id
			break
		}
	}
	return s, nil
}

func (s *Signer) loadKey(id string) error {
	path := filepath.Join(s.dir, id+".pem")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("localdev: read %s: %w", path, err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("localdev: %s: not a PEM block", path)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("localdev: %s: parse: %w", path, err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return fmt.Errorf("localdev: %s: not ed25519", path)
	}
	s.keys[id] = keyPair{pub: priv.Public().(ed25519.PublicKey), priv: priv}
	return nil
}

func (s *Signer) generateKey(id string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}
	block := &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	path := filepath.Join(s.dir, id+".pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		return err
	}
	s.keys[id] = keyPair{pub: pub, priv: priv}
	return nil
}

func (s *Signer) Sign(_ context.Context, keyID string, data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return ed25519.Sign(kp.priv, data), nil
}

func (s *Signer) ActiveKeyID(_ context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activeID == "" {
		return "", kms.ErrNoActiveKey
	}
	return s.activeID, nil
}

func (s *Signer) ActiveKeyIDs(_ context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.keys))
	for id := range s.keys {
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Signer) PublicKey(_ context.Context, keyID string) (ed25519.PublicKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kp, ok := s.keys[keyID]
	if !ok {
		return nil, kms.ErrKeyNotFound
	}
	return kp.pub, nil
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/kms/...`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/kms/localdev/
git commit -m "feat(kms): add disk-backed local-dev ed25519 Signer"
```

---

## Task 16: IR canonicalization for signing

**Files:**
- Create: `internal/sign/canonical.go`
- Create: `internal/sign/canonical_test.go`

**Why:** Signing requires a stable byte representation of `spec`. Map key order in JSON is non-deterministic; a minor serializer change would break all signatures. We canonicalize: sort map keys, omit `signature` itself, omit `boundDPU` if empty.

- [ ] **Step 1: Write failing tests**

Create `internal/sign/canonical_test.go`:

```go
package sign_test

import (
	"testing"

	"github.com/dpu-platform/platform/internal/sign"
)

func TestCanonicalIsStableAcrossMapOrder(t *testing.T) {
	a := map[string]interface{}{
		"b": 2,
		"a": 1,
		"c": map[string]interface{}{"y": "two", "x": "one"},
	}
	b := map[string]interface{}{
		"c": map[string]interface{}{"x": "one", "y": "two"},
		"a": 1,
		"b": 2,
	}
	ba, err := sign.Canonical(a)
	if err != nil {
		t.Fatalf("Canonical a: %v", err)
	}
	bb, err := sign.Canonical(b)
	if err != nil {
		t.Fatalf("Canonical b: %v", err)
	}
	if string(ba) != string(bb) {
		t.Fatalf("canonical outputs differ:\n  a=%s\n  b=%s", ba, bb)
	}
}

func TestCanonicalOmitsSignatureField(t *testing.T) {
	spec := map[string]interface{}{
		"tenantID":  "t1",
		"signature": map[string]interface{}{"keyID": "k", "value": "v"},
	}
	out, err := sign.Canonical(spec)
	if err != nil {
		t.Fatalf("Canonical: %v", err)
	}
	if string(out) != `{"tenantID":"t1"}` {
		t.Fatalf("unexpected: %s", out)
	}
}

func TestCanonicalOmitsEmptyBoundDPU(t *testing.T) {
	spec := map[string]interface{}{
		"tenantID": "t1",
		"boundDPU": "",
	}
	out, err := sign.Canonical(spec)
	if err != nil {
		t.Fatalf("Canonical: %v", err)
	}
	if string(out) != `{"tenantID":"t1"}` {
		t.Fatalf("unexpected: %s", out)
	}
}
```

- [ ] **Step 2: Run to see fail**

Run: `go test ./internal/sign/...`

Expected: FAIL (package missing).

- [ ] **Step 3: Implement canonicalization**

Create `internal/sign/canonical.go`:

```go
// Package sign provides canonical-JSON canonicalization for IR signing.
// Canonical output is RFC 8785-style: sorted map keys, no extra whitespace,
// with two IR-specific exclusions: the `signature` field itself, and an empty
// `boundDPU` field (included only once the scheduler binds).
package sign

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Canonical produces a deterministic JSON byte representation of the given
// spec value, excluding `signature` and omitting empty `boundDPU`.
// Input is typically a map[string]interface{} decoded from the IR spec.
func Canonical(v interface{}) ([]byte, error) {
	filtered := filter(v)
	var buf bytes.Buffer
	if err := encode(&buf, filtered); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func filter(v interface{}) interface{} {
	m, ok := v.(map[string]interface{})
	if !ok {
		return v
	}
	out := make(map[string]interface{}, len(m))
	for k, val := range m {
		if k == "signature" {
			continue
		}
		if k == "boundDPU" {
			if s, ok := val.(string); ok && s == "" {
				continue
			}
		}
		out[k] = filter(val)
	}
	return out
}

func encode(buf *bytes.Buffer, v interface{}) error {
	switch x := v.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			kb, err := json.Marshal(k)
			if err != nil {
				return err
			}
			buf.Write(kb)
			buf.WriteByte(':')
			if err := encode(buf, x[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	case []interface{}:
		buf.WriteByte('[')
		for i, item := range x {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := encode(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("canonical: marshal scalar: %w", err)
		}
		buf.Write(b)
	}
	return nil
}
```

- [ ] **Step 4: Run tests to confirm pass**

Run: `go test ./internal/sign/...`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/sign/
git commit -m "feat(sign): add canonical JSON for deterministic IR signing"
```

---

## Task 17: Sign + Verify helpers

**Files:**
- Create: `internal/sign/signer.go`
- Create: `internal/sign/signer_test.go`

- [ ] **Step 1: Write failing tests**

Create `internal/sign/signer_test.go`:

```go
package sign_test

import (
	"context"
	"encoding/base64"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms/memory"
	"github.com/dpu-platform/platform/internal/sign"
)

func TestSignAndVerifyRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("kms: %v", err)
	}
	spec := map[string]interface{}{
		"tenantID": "tenant-abc",
		"requirements": map[string]interface{}{
			"features": []interface{}{"vxlan", "stateful-fw"},
		},
	}
	sig, err := sign.SignSpec(ctx, s, spec)
	if err != nil {
		t.Fatalf("SignSpec: %v", err)
	}
	if sig.KeyID == "" {
		t.Fatalf("empty keyID")
	}
	if _, err := base64.StdEncoding.DecodeString(sig.Value); err != nil {
		t.Fatalf("signature not valid base64: %v", err)
	}

	if err := sign.VerifySpec(ctx, s, spec, sig); err != nil {
		t.Fatalf("VerifySpec: %v", err)
	}
}

func TestVerifyRejectsTamperedSpec(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	spec := map[string]interface{}{"tenantID": "a"}
	sig, _ := sign.SignSpec(ctx, s, spec)

	tampered := map[string]interface{}{"tenantID": "b"}
	if err := sign.VerifySpec(ctx, s, tampered, sig); err == nil {
		t.Fatalf("expected verify to fail on tampered spec")
	}
}

func TestVerifyRejectsUnknownKeyID(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	spec := map[string]interface{}{"tenantID": "a"}
	sig := &irv1.Signature{KeyID: "bogus-key", Value: "AAAA"}
	if err := sign.VerifySpec(ctx, s, spec, sig); err == nil {
		t.Fatalf("expected verify to fail on unknown key")
	}
}
```

- [ ] **Step 2: Run failing tests**

Run: `go test ./internal/sign/...`

Expected: FAIL (SignSpec/VerifySpec undefined).

- [ ] **Step 3: Implement helpers**

Create `internal/sign/signer.go`:

```go
package sign

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms"
)

var ErrInvalidSignature = errors.New("sign: signature verification failed")

// SignSpec canonicalizes spec and signs it with the KMS's current active key.
func SignSpec(ctx context.Context, s kms.Signer, spec interface{}) (*irv1.Signature, error) {
	keyID, err := s.ActiveKeyID(ctx)
	if err != nil {
		return nil, fmt.Errorf("sign: active key: %w", err)
	}
	canon, err := Canonical(spec)
	if err != nil {
		return nil, fmt.Errorf("sign: canonical: %w", err)
	}
	raw, err := s.Sign(ctx, keyID, canon)
	if err != nil {
		return nil, fmt.Errorf("sign: kms sign: %w", err)
	}
	return &irv1.Signature{
		KeyID: keyID,
		Value: base64.StdEncoding.EncodeToString(raw),
	}, nil
}

// VerifySpec recanonicalizes spec and verifies the signature against the key
// named in sig.KeyID. Returns ErrInvalidSignature if the key is unknown or
// the bytes don't verify.
func VerifySpec(ctx context.Context, s kms.Signer, spec interface{}, sig *irv1.Signature) error {
	if sig == nil {
		return fmt.Errorf("%w: nil signature", ErrInvalidSignature)
	}
	pub, err := s.PublicKey(ctx, sig.KeyID)
	if err != nil {
		return fmt.Errorf("%w: lookup key %s: %v", ErrInvalidSignature, sig.KeyID, err)
	}
	raw, err := base64.StdEncoding.DecodeString(sig.Value)
	if err != nil {
		return fmt.Errorf("%w: decode: %v", ErrInvalidSignature, err)
	}
	canon, err := Canonical(spec)
	if err != nil {
		return fmt.Errorf("sign: canonical: %w", err)
	}
	if !ed25519.Verify(pub, canon, raw) {
		return ErrInvalidSignature
	}
	return nil
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/sign/...`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/sign/signer.go internal/sign/signer_test.go
git commit -m "feat(sign): add SignSpec and VerifySpec helpers"
```

---

## Task 18: Validating webhook — IRObject validator

**Files:**
- Create: `internal/webhook/validating/irobject.go`
- Create: `internal/webhook/validating/irobject_test.go`

- [ ] **Step 1: Write failing tests**

Create `internal/webhook/validating/irobject_test.go`:

```go
package validating_test

import (
	"context"
	"strings"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func newVNIC(tenantID string, features []string) *irv1.VNIC {
	return &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "test-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     tenantID,
				Requirements: irv1.Requirements{Features: features},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
}

func TestValidateRejectsEmptyTenantID(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("", []string{"vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "tenantID") {
		t.Fatalf("expected tenantID error, got %v", err)
	}
}

func TestValidateRejectsTenantIsolationMissing(t *testing.T) {
	v := validating.NewIRObjectValidator()
	// requirements features do NOT include "tenant-isolation"
	err := v.Validate(context.Background(), newVNIC("t1", []string{"vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "tenant-isolation") {
		t.Fatalf("expected tenant-isolation requirement error, got %v", err)
	}
}

func TestValidateAcceptsValidIRObject(t *testing.T) {
	v := validating.NewIRObjectValidator()
	err := v.Validate(context.Background(), newVNIC("t1", []string{"vxlan", "tenant-isolation"}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
```

- [ ] **Step 2: Run to see fail**

Run: `go test ./internal/webhook/validating/...`

Expected: FAIL (package missing).

- [ ] **Step 3: Implement the validator**

Create `internal/webhook/validating/irobject.go`:

```go
// Package validating implements admission validators for IR and tenant kinds.
package validating

import (
	"context"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

// IRObjectValidator validates the common IRObjectSpec envelope on all IR kinds.
type IRObjectValidator struct{}

func NewIRObjectValidator() *IRObjectValidator { return &IRObjectValidator{} }

// irSpecAccessor is implemented by every IR kind so the validator can reach
// the common envelope without type-switching on every kind.
type irSpecAccessor interface {
	IRSpec() *irv1.IRObjectSpec
}

func (v *IRObjectValidator) Validate(_ context.Context, obj interface{}) error {
	acc, ok := obj.(irSpecAccessor)
	if !ok {
		return fmt.Errorf("validate: %T does not expose IRSpec()", obj)
	}
	spec := acc.IRSpec()
	if spec.TenantID == "" {
		return fmt.Errorf("validate: tenantID must be non-empty")
	}
	if len(spec.Requirements.Features) == 0 {
		return fmt.Errorf("validate: requirements.features must be non-empty")
	}
	if !contains(spec.Requirements.Features, "tenant-isolation") {
		return fmt.Errorf("validate: requirements.features must include 'tenant-isolation'")
	}
	return nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Add `IRSpec()` method on VNIC so it satisfies the accessor**

Edit `api/ir/v1/vnic_types.go` to add:

```go
// IRSpec returns a pointer to the embedded IRObjectSpec for admission validation.
func (v *VNIC) IRSpec() *IRObjectSpec { return &v.Spec.IRObjectSpec }
```

Add the equivalent method to every other IR kind file (L2Domain, L3Router, RouteTable, Encapsulation, FirewallPolicy, FirewallBinding, IPsecTunnel, MACsecLink). Each gets one line:

```go
func (x *<Kind>) IRSpec() *IRObjectSpec { return &x.Spec.IRObjectSpec }
```

- [ ] **Step 5: Run tests**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/webhook/validating/ api/ir/v1/
git commit -m "feat(webhook): add IRObject admission validator"
```

---

## Task 19: Validating webhook — NetworkIntent validator (with SKU existence check)

**Why:** Tenants must not be able to create `NetworkIntent` with a SKU that isn't in the platform `SKUCatalog`. Rejecting at admission gives tenants an immediate, clear error; failing later at the compiler produces a bad UX and burns apiserver writes on garbage intents. The validator takes a `SKULookup` interface so tests don't need a live k8s client.

**Files:**
- Create: `internal/webhook/validating/networkintent.go`
- Create: `internal/webhook/validating/networkintent_test.go`
- Create: `internal/webhook/validating/skulookup.go`

- [ ] **Step 1: Define the SKULookup interface**

Create `internal/webhook/validating/skulookup.go`:

```go
package validating

import "context"

// SKULookup returns whether a SKU name exists in the platform catalog.
// Implementations: a k8s-client-backed one in the webhook binary, a
// map-backed fake in tests.
type SKULookup interface {
	Exists(ctx context.Context, sku string) (bool, error)
}

// FakeSKULookup is a map-backed test double.
type FakeSKULookup map[string]struct{}

func (f FakeSKULookup) Exists(_ context.Context, sku string) (bool, error) {
	_, ok := f[sku]
	return ok, nil
}
```

- [ ] **Step 2: Write failing tests**

Create `internal/webhook/validating/networkintent_test.go`:

```go
package validating_test

import (
	"context"
	"strings"
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func validCatalog() validating.FakeSKULookup {
	return validating.FakeSKULookup{"network-std": {}, "network-premium": {}}
}

func TestNetworkIntentValidateRejectsEmptySKU(t *testing.T) {
	v := validating.NewNetworkIntentValidator(validCatalog())
	in := &tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "n1", Namespace: "tenant-t1"},
		Spec:       tenantv1.NetworkIntentSpec{SKU: "", Region: "us-east-1"},
	}
	err := v.Validate(context.Background(), in)
	if err == nil || !strings.Contains(err.Error(), "sku") {
		t.Fatalf("expected SKU error, got %v", err)
	}
}

func TestNetworkIntentValidateRejectsEmptyRegion(t *testing.T) {
	v := validating.NewNetworkIntentValidator(validCatalog())
	in := &tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "n1", Namespace: "tenant-t1"},
		Spec:       tenantv1.NetworkIntentSpec{SKU: "network-std", Region: ""},
	}
	err := v.Validate(context.Background(), in)
	if err == nil || !strings.Contains(err.Error(), "region") {
		t.Fatalf("expected region error, got %v", err)
	}
}

func TestNetworkIntentValidateRejectsUnknownSKU(t *testing.T) {
	v := validating.NewNetworkIntentValidator(validCatalog())
	in := &tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "n1", Namespace: "tenant-t1"},
		Spec:       tenantv1.NetworkIntentSpec{SKU: "does-not-exist", Region: "us-east-1"},
	}
	err := v.Validate(context.Background(), in)
	if err == nil || !strings.Contains(err.Error(), "does-not-exist") {
		t.Fatalf("expected unknown-sku error, got %v", err)
	}
}

func TestNetworkIntentValidateAcceptsValid(t *testing.T) {
	v := validating.NewNetworkIntentValidator(validCatalog())
	in := &tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "n1", Namespace: "tenant-t1"},
		Spec:       tenantv1.NetworkIntentSpec{SKU: "network-std", Region: "us-east-1"},
	}
	if err := v.Validate(context.Background(), in); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}
```

- [ ] **Step 3: Run to see fail**

Run: `go test ./internal/webhook/validating/...`

Expected: FAIL.

- [ ] **Step 4: Implement**

Create `internal/webhook/validating/networkintent.go`:

```go
package validating

import (
	"context"
	"fmt"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
)

type NetworkIntentValidator struct {
	catalog SKULookup
}

func NewNetworkIntentValidator(catalog SKULookup) *NetworkIntentValidator {
	return &NetworkIntentValidator{catalog: catalog}
}

func (v *NetworkIntentValidator) Validate(ctx context.Context, obj interface{}) error {
	in, ok := obj.(*tenantv1.NetworkIntent)
	if !ok {
		return fmt.Errorf("validate: expected *NetworkIntent, got %T", obj)
	}
	if in.Spec.SKU == "" {
		return fmt.Errorf("validate: spec.sku must be non-empty")
	}
	if in.Spec.Region == "" {
		return fmt.Errorf("validate: spec.region must be non-empty")
	}
	ok, err := v.catalog.Exists(ctx, in.Spec.SKU)
	if err != nil {
		return fmt.Errorf("validate: sku lookup: %w", err)
	}
	if !ok {
		return fmt.Errorf("validate: unknown SKU %q (not in SKUCatalog)", in.Spec.SKU)
	}
	return nil
}
```

- [ ] **Step 5: Run tests**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/webhook/validating/networkintent.go internal/webhook/validating/networkintent_test.go internal/webhook/validating/skulookup.go
git commit -m "feat(webhook): add NetworkIntent validator with SKU existence check"
```

**Note for Task 22 (handlers):** the webhook binary will need a real `SKULookup` impl that reads `SKUCatalog` CRs from the apiserver. A client-backed impl is added there.

---

## Task 19b: Validating webhook — DPUCapability validator

**Why (R2 §3):** Tenant isolation is the single highest-consequence invariant in the platform. Every DPU that accepts tenant workloads must declare `tenant-isolation` in its capability manifest. If a buggy or compromised agent publishes a `DPUCapability` without it, the scheduler could still pick it (since scheduler logic is written assuming the invariant holds). Defense in depth: reject at admission.

**Files:**
- Create: `internal/webhook/validating/dpucapability.go`
- Create: `internal/webhook/validating/dpucapability_test.go`

- [ ] **Step 1: Write failing tests**

Create `internal/webhook/validating/dpucapability_test.go`:

```go
package validating_test

import (
	"context"
	"strings"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func newCap(vendor string, features []string) *irv1.DPUCapability {
	return &irv1.DPUCapability{
		ObjectMeta: metav1.ObjectMeta{Name: "dpu-1"},
		Spec: irv1.DPUCapabilitySpec{
			Vendor:   vendor,
			Model:    "BF3",
			Features: features,
			Host:     "host-a",
			Shard:    "us-east-1-shard-0",
			Attestation: irv1.AttestationInfo{
				SPIFFEID: "spiffe://platform/dpu/host-a",
			},
		},
	}
}

func TestDPUCapabilityRejectsUnknownVendor(t *testing.T) {
	v := validating.NewDPUCapabilityValidator()
	err := v.Validate(context.Background(), newCap("acme-inc", []string{"tenant-isolation", "vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "vendor") {
		t.Fatalf("expected vendor error, got %v", err)
	}
}

func TestDPUCapabilityRejectsMissingTenantIsolation(t *testing.T) {
	v := validating.NewDPUCapabilityValidator()
	err := v.Validate(context.Background(), newCap("bluefield", []string{"vxlan"}))
	if err == nil || !strings.Contains(err.Error(), "tenant-isolation") {
		t.Fatalf("expected tenant-isolation error, got %v", err)
	}
}

func TestDPUCapabilityRejectsMissingSPIFFEID(t *testing.T) {
	v := validating.NewDPUCapabilityValidator()
	c := newCap("bluefield", []string{"tenant-isolation", "vxlan"})
	c.Spec.Attestation.SPIFFEID = ""
	err := v.Validate(context.Background(), c)
	if err == nil || !strings.Contains(err.Error(), "spiffeID") {
		t.Fatalf("expected spiffeID error, got %v", err)
	}
}

func TestDPUCapabilityAcceptsValid(t *testing.T) {
	v := validating.NewDPUCapabilityValidator()
	err := v.Validate(context.Background(), newCap("bluefield", []string{"tenant-isolation", "vxlan"}))
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}
```

- [ ] **Step 2: Run to see fail**

Run: `go test ./internal/webhook/validating/...`

Expected: FAIL.

- [ ] **Step 3: Implement**

Create `internal/webhook/validating/dpucapability.go`:

```go
package validating

import (
	"context"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
)

var knownVendors = map[string]struct{}{
	"bluefield": {},
	"intel-ipu": {},
	"xsight":    {},
}

type DPUCapabilityValidator struct{}

func NewDPUCapabilityValidator() *DPUCapabilityValidator { return &DPUCapabilityValidator{} }

func (v *DPUCapabilityValidator) Validate(_ context.Context, obj interface{}) error {
	c, ok := obj.(*irv1.DPUCapability)
	if !ok {
		return fmt.Errorf("validate: expected *DPUCapability, got %T", obj)
	}
	if _, known := knownVendors[c.Spec.Vendor]; !known {
		return fmt.Errorf("validate: unknown vendor %q (want one of bluefield, intel-ipu, xsight)", c.Spec.Vendor)
	}
	if !contains(c.Spec.Features, "tenant-isolation") {
		return fmt.Errorf("validate: DPUCapability must declare 'tenant-isolation' in features (R2 §3 requirement)")
	}
	if c.Spec.Attestation.SPIFFEID == "" {
		return fmt.Errorf("validate: attestation.spiffeID must be non-empty")
	}
	if c.Spec.Host == "" {
		return fmt.Errorf("validate: host must be non-empty")
	}
	return nil
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/webhook/validating/dpucapability.go internal/webhook/validating/dpucapability_test.go
git commit -m "feat(webhook): add DPUCapability validator enforcing tenant-isolation"
```

---

## Task 20: Signing webhook mutator

**Files:**
- Create: `internal/webhook/signing/mutator.go`
- Create: `internal/webhook/signing/mutator_test.go`

- [ ] **Step 1: Write failing tests**

Create `internal/webhook/signing/mutator_test.go`:

```go
package signing_test

import (
	"context"
	"encoding/json"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms/memory"
	"github.com/dpu-platform/platform/internal/sign"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMutateAddsSignatureToVNIC(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	m := signing.NewMutator(s)

	vnic := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "v1"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan", "tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	if err := m.Mutate(ctx, vnic); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if vnic.Spec.Signature == nil {
		t.Fatalf("expected signature set")
	}
	if vnic.Spec.Signature.KeyID == "" || vnic.Spec.Signature.Value == "" {
		t.Fatalf("empty signature fields")
	}

	// The signature should verify against the same spec.
	specMap := mustMap(t, vnic.Spec)
	if err := sign.VerifySpec(ctx, s, specMap, vnic.Spec.Signature); err != nil {
		t.Fatalf("signature did not verify: %v", err)
	}
}

func TestMutateReplacesExistingSignature(t *testing.T) {
	ctx := context.Background()
	s, _ := memory.New()
	m := signing.NewMutator(s)
	vnic := &irv1.VNIC{
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan", "tenant-isolation"}},
				Signature:    &irv1.Signature{KeyID: "stale", Value: "AAAA"},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	if err := m.Mutate(ctx, vnic); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if vnic.Spec.Signature.KeyID == "stale" {
		t.Fatalf("expected signature replaced")
	}
}

func mustMap(t *testing.T, spec interface{}) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}
```

- [ ] **Step 2: Run to see fail**

Run: `go test ./internal/webhook/signing/...`

Expected: FAIL.

- [ ] **Step 3: Implement mutator**

Create `internal/webhook/signing/mutator.go`:

```go
// Package signing implements the mutating admission webhook that signs IR specs.
package signing

import (
	"context"
	"encoding/json"
	"fmt"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms"
	"github.com/dpu-platform/platform/internal/sign"
)

type specSetter interface {
	IRSpec() *irv1.IRObjectSpec
}

// Mutator signs IR object specs via the KMS on admission.
type Mutator struct {
	signer kms.Signer
}

func NewMutator(s kms.Signer) *Mutator { return &Mutator{signer: s} }

// Mutate clears any existing signature, canonicalizes spec, signs, and writes
// the resulting signature back into spec.signature.
func (m *Mutator) Mutate(ctx context.Context, obj interface{}) error {
	acc, ok := obj.(specSetter)
	if !ok {
		return fmt.Errorf("signing: %T does not expose IRSpec()", obj)
	}
	spec := acc.IRSpec()
	spec.Signature = nil

	// Convert the concrete spec (the outer struct containing IRObjectSpec) to a
	// map so canonicalization can exclude `signature` uniformly across all IR
	// kinds. Marshal the full parent spec, not just the envelope, so fields
	// like VNIC.MACAddress also participate in the signature.
	parentSpec, err := specOf(obj)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(parentSpec)
	if err != nil {
		return fmt.Errorf("signing: marshal: %w", err)
	}
	var asMap map[string]interface{}
	if err := json.Unmarshal(raw, &asMap); err != nil {
		return fmt.Errorf("signing: unmarshal: %w", err)
	}
	sig, err := sign.SignSpec(ctx, m.signer, asMap)
	if err != nil {
		return err
	}
	spec.Signature = sig
	return nil
}

// specOf returns the Spec field of the concrete IR object via reflection-free
// type switch. Each new IR kind must be added here.
func specOf(obj interface{}) (interface{}, error) {
	switch x := obj.(type) {
	case *irv1.VNIC:
		return x.Spec, nil
	case *irv1.L2Domain:
		return x.Spec, nil
	case *irv1.L3Router:
		return x.Spec, nil
	case *irv1.RouteTable:
		return x.Spec, nil
	case *irv1.Encapsulation:
		return x.Spec, nil
	case *irv1.FirewallPolicy:
		return x.Spec, nil
	case *irv1.FirewallBinding:
		return x.Spec, nil
	case *irv1.IPsecTunnel:
		return x.Spec, nil
	case *irv1.MACsecLink:
		return x.Spec, nil
	default:
		return nil, fmt.Errorf("signing: unsupported IR kind %T", obj)
	}
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/webhook/signing/
git commit -m "feat(webhook): add IR signing mutator"
```

---

## Task 21: Webhook server binary + admission handlers

**Files (all created together so the commit is green):**
- Create: `cmd/admission-webhook/main.go`
- Create: `cmd/admission-webhook/handlers.go`
- Create: `cmd/admission-webhook/handlers_test.go`
- Create: `internal/webhook/validating/k8scatalog.go`

**Why merged:** writing `main.go` alone leaves a broken build (it references handlers defined in the old Task 22). `git bisect` would land on a non-building commit. Ship both files in one commit.

- [ ] **Step 1: Write the webhook server entry point**

Create `cmd/admission-webhook/main.go`:

```go
// Command admission-webhook runs the validating + signing admission webhooks.
package main

import (
	"flag"
	"fmt"
	"os"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/kms/localdev"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"

	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func main() {
	var (
		kmsDir      string
		certDir     string
		port        int
		metricsAddr string
	)
	flag.StringVar(&kmsDir, "kms-dir", "/var/run/kms", "directory for local-dev signing keys")
	flag.StringVar(&certDir, "cert-dir", "/var/run/webhook-certs", "TLS cert directory")
	flag.IntVar(&port, "port", 9443, "webhook server port")
	flag.StringVar(&metricsAddr, "metrics-addr", ":8080", "metrics bind address")
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	scheme := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(scheme)
	_ = irv1.AddToScheme(scheme)
	_ = tenantv1.AddToScheme(scheme)

	s, err := localdev.Open(kmsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kms open: %v\n", err)
		os.Exit(1)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), manager.Options{
		Scheme:                 scheme,
		Metrics:                manager.Options{}.Metrics,
		HealthProbeBindAddress: ":8081",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "manager: %v\n", err)
		os.Exit(1)
	}

	catalog := validating.NewK8sSKULookup(mgr.GetClient())

	hookServer := mgr.GetWebhookServer()
	hookServer.Register("/validate-ir-vnic",
		&admission.Webhook{Handler: vnicValidator{}})
	hookServer.Register("/validate-ir-dpucapability",
		&admission.Webhook{Handler: dpuCapabilityValidator{}})
	hookServer.Register("/validate-tenant-networkintent",
		&admission.Webhook{Handler: networkIntentValidator{catalog: catalog}})
	hookServer.Register("/mutate-ir-sign",
		&admission.Webhook{Handler: signingHandler{mut: signing.NewMutator(s)}})

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		fmt.Fprintf(os.Stderr, "manager start: %v\n", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 2: Write the k8s-client-backed SKULookup**

Create `internal/webhook/validating/k8scatalog.go`:

```go
package validating

import (
	"context"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// K8sSKULookup reads SKUCatalog CRs via the controller-runtime client.
type K8sSKULookup struct {
	c client.Client
}

func NewK8sSKULookup(c client.Client) *K8sSKULookup { return &K8sSKULookup{c: c} }

func (l *K8sSKULookup) Exists(ctx context.Context, sku string) (bool, error) {
	list := &irv1.SKUCatalogList{}
	if err := l.c.List(ctx, list); err != nil {
		return false, err
	}
	for _, cat := range list.Items {
		for _, entry := range cat.Spec.SKUs {
			if entry.Name == sku {
				return true, nil
			}
		}
	}
	return false, nil
}
```

- [ ] **Step 3: Write failing tests for handlers**

Create `cmd/admission-webhook/handlers_test.go`:

```go
package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms/memory"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"

	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func TestVNICValidatorRejectsMissingTenantIsolation(t *testing.T) {
	h := vnicValidator{}
	vnic := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "v"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan"}}, // no tenant-isolation
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	raw, _ := json.Marshal(vnic)
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Create,
			Object:    runtime.RawExtension{Raw: raw},
		},
	}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected not allowed")
	}
	if resp.Result == nil || int(resp.Result.Code) != http.StatusForbidden {
		t.Fatalf("expected 403, got %+v", resp.Result)
	}
}

func TestSigningHandlerAddsSignaturePatch(t *testing.T) {
	s, _ := memory.New()
	h := signingHandler{mut: signing.NewMutator(s)}
	vnic := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "v"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan", "tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	raw, _ := json.Marshal(vnic)
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Create,
			Kind:      metav1.GroupVersionKind{Group: "ir.dpu.platform", Version: "v1", Kind: "VNIC"},
			Object:    runtime.RawExtension{Raw: raw},
		},
	}
	resp := h.Handle(context.Background(), req)
	if !resp.Allowed {
		t.Fatalf("expected allowed, got %+v", resp.Result)
	}
	if len(resp.Patches) == 0 {
		t.Fatalf("expected JSON patch with signature")
	}
}

func TestNetworkIntentValidatorRejectsUnknownSKU(t *testing.T) {
	h := networkIntentValidator{catalog: validating.FakeSKULookup{"network-std": {}}}
	in := &tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "n", Namespace: "tenant-1"},
		Spec:       tenantv1.NetworkIntentSpec{SKU: "does-not-exist", Region: "us-east-1"},
	}
	raw, _ := json.Marshal(in)
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Create,
			Object:    runtime.RawExtension{Raw: raw},
		},
	}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected not allowed")
	}
}

func TestDPUCapabilityValidatorRejectsMissingTenantIsolation(t *testing.T) {
	h := dpuCapabilityValidator{}
	c := &irv1.DPUCapability{
		ObjectMeta: metav1.ObjectMeta{Name: "d"},
		Spec: irv1.DPUCapabilitySpec{
			Vendor:      "bluefield",
			Model:       "BF3",
			Features:    []string{"vxlan"}, // no tenant-isolation
			Host:        "h",
			Shard:       "s",
			Attestation: irv1.AttestationInfo{SPIFFEID: "spiffe://x"},
		},
	}
	raw, _ := json.Marshal(c)
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Create,
			Object:    runtime.RawExtension{Raw: raw},
		},
	}
	resp := h.Handle(context.Background(), req)
	if resp.Allowed {
		t.Fatalf("expected not allowed")
	}
}
```

- [ ] **Step 4: Run to see fail**

Run: `go test ./cmd/admission-webhook/...`

Expected: FAIL.

- [ ] **Step 5: Implement handlers**

Create `cmd/admission-webhook/handlers.go`:

```go
package main

import (
	"context"
	"encoding/json"
	"net/http"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"

	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

type vnicValidator struct{}

func (vnicValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	vnic := &irv1.VNIC{}
	if err := json.Unmarshal(req.Object.Raw, vnic); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := validating.NewIRObjectValidator().Validate(ctx, vnic); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

type networkIntentValidator struct {
	catalog validating.SKULookup
}

func (h networkIntentValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	in := &tenantv1.NetworkIntent{}
	if err := json.Unmarshal(req.Object.Raw, in); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := validating.NewNetworkIntentValidator(h.catalog).Validate(ctx, in); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

type dpuCapabilityValidator struct{}

func (dpuCapabilityValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	c := &irv1.DPUCapability{}
	if err := json.Unmarshal(req.Object.Raw, c); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := validating.NewDPUCapabilityValidator().Validate(ctx, c); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

type signingHandler struct {
	mut *signing.Mutator
}

func (h signingHandler) Handle(ctx context.Context, req admission.Request) admission.Response {
	obj, err := decodeIR(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := h.mut.Mutate(ctx, obj); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	mutated, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, mutated)
}

func decodeIR(req admission.Request) (interface{}, error) {
	switch req.Kind.Kind {
	case "VNIC":
		v := &irv1.VNIC{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "L2Domain":
		v := &irv1.L2Domain{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "L3Router":
		v := &irv1.L3Router{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "RouteTable":
		v := &irv1.RouteTable{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "Encapsulation":
		v := &irv1.Encapsulation{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "FirewallPolicy":
		v := &irv1.FirewallPolicy{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "FirewallBinding":
		v := &irv1.FirewallBinding{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "IPsecTunnel":
		v := &irv1.IPsecTunnel{}
		return v, json.Unmarshal(req.Object.Raw, v)
	case "MACsecLink":
		v := &irv1.MACsecLink{}
		return v, json.Unmarshal(req.Object.Raw, v)
	default:
		return nil, &admissionDecodeError{kind: req.Kind.Kind}
	}
}

type admissionDecodeError struct{ kind string }

func (e *admissionDecodeError) Error() string { return "unsupported IR kind: " + e.kind }
```

- [ ] **Step 6: Build + run tests**

Run: `go build ./... && go test ./...`

Expected: PASS across the whole tree. This is the first commit where the webhook binary actually compiles.

- [ ] **Step 7: Commit**

```bash
git add cmd/admission-webhook/ internal/webhook/validating/k8scatalog.go
git commit -m "feat(cmd): add admission-webhook server with handlers, SKU lookup, and DPUCapability validation"
```

---

## Task 22: Webhook manifests + kind integration test

**Files:**
- Create: `config/webhook/manifests.yaml`
- Create: `test/e2e/webhook_kind_test.go`
- Create: `hack/kind-setup.sh`

- [ ] **Step 1: Webhook configuration manifests**

Create `config/webhook/manifests.yaml`:

```yaml
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingWebhookConfiguration
metadata:
  name: ir-validating
webhooks:
  - name: vnic.ir.dpu.platform
    admissionReviewVersions: ["v1"]
    sideEffects: None
    failurePolicy: Fail
    clientConfig:
      service:
        namespace: dpu-platform
        name: admission-webhook
        path: /validate-ir-vnic
    rules:
      - apiGroups: ["ir.dpu.platform"]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["vnics"]
  - name: networkintent.tenant.dpu.platform
    admissionReviewVersions: ["v1"]
    sideEffects: None
    failurePolicy: Fail
    clientConfig:
      service:
        namespace: dpu-platform
        name: admission-webhook
        path: /validate-tenant-networkintent
    rules:
      - apiGroups: ["tenant.dpu.platform"]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["networkintents"]
  - name: dpucapability.ir.dpu.platform
    admissionReviewVersions: ["v1"]
    sideEffects: None
    failurePolicy: Fail
    clientConfig:
      service:
        namespace: dpu-platform
        name: admission-webhook
        path: /validate-ir-dpucapability
    rules:
      - apiGroups: ["ir.dpu.platform"]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["dpucapabilities"]
---
apiVersion: admissionregistration.k8s.io/v1
kind: MutatingWebhookConfiguration
metadata:
  name: ir-signing
webhooks:
  - name: sign.ir.dpu.platform
    admissionReviewVersions: ["v1"]
    sideEffects: None
    failurePolicy: Fail
    clientConfig:
      service:
        namespace: dpu-platform
        name: admission-webhook
        path: /mutate-ir-sign
    rules:
      - apiGroups: ["ir.dpu.platform"]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources:
          ["vnics","l2domains","l3routers","routetables","encapsulations",
           "firewallpolicies","firewallbindings","ipsectunnels","macseclinks"]
```

- [ ] **Step 2: Kind setup script**

Create `hack/kind-setup.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
CLUSTER=${CLUSTER:-dpu-platform-e2e}
kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true
kind create cluster --name "$CLUSTER" --wait 60s
kubectl apply -f config/crd/bases/
# Webhook deployment + service + self-signed certs applied by the test harness.
```

Make executable: `chmod +x hack/kind-setup.sh`

- [ ] **Step 3: Write kind E2E test**

Create `test/e2e/webhook_kind_test.go`:

```go
//go:build e2e
// +build e2e

package e2e_test

import (
	"context"
	"os/exec"
	"testing"
	"time"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestCreateVNICMissingTenantIsolationIsRejected(t *testing.T) {
	if err := exec.Command("hack/kind-setup.sh").Run(); err != nil {
		t.Skipf("kind cluster unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = irv1.AddToScheme(sch)
	_ = tenantv1.AddToScheme(sch)

	cfg, err := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	if err != nil {
		t.Fatalf("kubeconfig: %v", err)
	}
	c, err := client.New(cfg, client.Options{Scheme: sch})
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	bad := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "bad-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan"}}, // no tenant-isolation
			},
			MACAddress:  "02:00:00:00:00:01",
			AttachPoint: "sf0",
		},
	}
	err = c.Create(ctx, bad)
	if err == nil {
		t.Fatalf("expected admission to reject VNIC without tenant-isolation")
	}
}

func TestCreateValidVNICGetsSignature(t *testing.T) {
	if err := exec.Command("hack/kind-setup.sh").Run(); err != nil {
		t.Skipf("kind cluster unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	sch := runtime.NewScheme()
	_ = scheme.AddToScheme(sch)
	_ = irv1.AddToScheme(sch)

	cfg, err := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	if err != nil {
		t.Fatalf("kubeconfig: %v", err)
	}
	c, err := client.New(cfg, client.Options{Scheme: sch})
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	good := &irv1.VNIC{
		ObjectMeta: metav1.ObjectMeta{Name: "good-vnic"},
		Spec: irv1.VNICSpec{
			IRObjectSpec: irv1.IRObjectSpec{
				TenantID:     "t1",
				Requirements: irv1.Requirements{Features: []string{"vxlan", "tenant-isolation"}},
			},
			MACAddress:  "02:00:00:00:00:02",
			AttachPoint: "sf1",
		},
	}
	if err := c.Create(ctx, good); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Re-fetch to see the mutated spec.
	got := &irv1.VNIC{}
	if err := c.Get(ctx, client.ObjectKey{Name: "good-vnic"}, got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Spec.Signature == nil {
		t.Fatalf("expected signature set by mutating webhook")
	}
}
```

- [ ] **Step 4: Add Makefile E2E target**

Edit `Makefile` — append:

```makefile
.PHONY: e2e
e2e:
	$(GO) test -tags=e2e ./test/e2e/... -v -timeout=5m
```

- [ ] **Step 5: Run unit suite to confirm still green**

Run: `make test`

Expected: PASS. (E2E requires kind + a running webhook deployment; not part of `make test`.)

- [ ] **Step 6: Commit**

```bash
git add config/webhook/ hack/ test/e2e/ Makefile
git commit -m "feat(e2e): add kind integration test harness for webhooks"
```

---

## Task 23: Pin CRD manifest against a golden file

**Files:**
- Create: `test/golden/vnic_crd_test.go`

**Why:** CRD schema drift is invisible in unit tests. Golden-file comparison catches unintended schema changes (e.g., removing a required field) in review.

- [ ] **Step 1: Write golden-file test**

Create `test/golden/vnic_crd_test.go`:

```go
package golden_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVNICCRDContainsRequiredInvariants(t *testing.T) {
	path := filepath.Join("..", "..", "config", "crd", "bases", "ir.dpu.platform_vnics.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	content := string(data)

	mustContain := []string{
		"kind: CustomResourceDefinition",
		"group: ir.dpu.platform",
		"kind: VNIC",
		"scope: Cluster",
		"tenantID",
		"macAddress",
		"attachPoint",
		"requirements",
		"features",
	}
	for _, s := range mustContain {
		if !strings.Contains(content, s) {
			t.Errorf("VNIC CRD missing required field/text: %q", s)
		}
	}
}
```

- [ ] **Step 2: Run to confirm passes**

Run: `go test ./test/golden/...`

Expected: PASS (assuming Task 4's manifest is on disk).

- [ ] **Step 3: Commit**

```bash
git add test/golden/
git commit -m "test(golden): pin VNIC CRD schema invariants"
```

---

## Task 24: Full-suite verification + CI-ready entry

**Files:**
- Modify: `Makefile`
- Create: `.github/workflows/ci.yml`

- [ ] **Step 1: Add `make all` verification target**

Edit `Makefile` — append:

```makefile
.PHONY: all
all: generate manifests fmt vet test

.PHONY: ci
ci: all
	@echo "CI checks passed."
```

- [ ] **Step 2: Add GitHub Actions workflow**

Create `.github/workflows/ci.yml`:

```yaml
name: CI
on:
  pull_request:
  push:
    branches: [master, main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - name: Verify generated code is up to date
        run: |
          make generate manifests
          git diff --exit-code || (echo "generated code out of date; run 'make generate manifests'" && exit 1)
      - name: Unit tests
        run: make test
      - name: Vet
        run: make vet
```

- [ ] **Step 3: Run the full verification locally**

Run: `make all`

Expected: PASS, with no diff from `make generate manifests`.

- [ ] **Step 4: Commit**

```bash
git add Makefile .github/
git commit -m "ci: add CI workflow and make-all target"
```

---

## Task 25: Subsystem-1 exit demo script

**Files:**
- Create: `hack/demo-subsystem-1.sh`

**Why:** A single script future subsystems can run to prove the foundation is live in kind. Also doubles as docs for what "Subsystem 1 done" means.

- [ ] **Step 1: Write the demo script**

Create `hack/demo-subsystem-1.sh`:

```bash
#!/usr/bin/env bash
# Demonstrates Subsystem 1 exit criteria:
#   1. Kind cluster comes up
#   2. CRDs install cleanly
#   3. Webhook server runs and rejects bad VNIC
#   4. Webhook server signs valid VNIC on admission
set -euo pipefail

CLUSTER=${CLUSTER:-dpu-platform-demo}

echo "==> 1. Boot kind cluster"
kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true
kind create cluster --name "$CLUSTER" --wait 60s

echo "==> 2. Install CRDs"
kubectl apply -f config/crd/bases/

echo "==> 3. Deploy webhook (requires pre-built image; skip if not present)"
if docker image inspect dpu-platform/admission-webhook:dev >/dev/null 2>&1; then
  kubectl create namespace dpu-platform || true
  kind load docker-image dpu-platform/admission-webhook:dev --name "$CLUSTER"
  kubectl apply -f config/webhook/manifests.yaml
else
  echo "  (skipping webhook deploy — no dev image built)"
fi

echo "==> 4. Try to create a bad VNIC (no tenant-isolation)"
cat <<EOF | kubectl apply -f - && { echo "FAIL: bad VNIC was accepted"; exit 1; } || echo "  rejected (good)"
apiVersion: ir.dpu.platform/v1
kind: VNIC
metadata:
  name: bad-vnic
spec:
  tenantID: t1
  requirements:
    features: [vxlan]
  macAddress: "02:00:00:00:00:03"
  attachPoint: sf0
EOF

echo ""
echo "Subsystem 1 demo complete."
```

Make executable: `chmod +x hack/demo-subsystem-1.sh`

- [ ] **Step 2: Commit**

```bash
git add hack/demo-subsystem-1.sh
git commit -m "docs(hack): add Subsystem 1 exit demo script"
```

---

## Subsystem 1 Exit Criteria

Before writing the Subsystem 2 (Intent Compiler) plan, confirm all of these:

- [ ] `make all` passes locally and in CI. Every commit on the branch builds green (no broken intermediate states).
- [ ] All 13 IR/tenant CRD kinds have manifests in `config/crd/bases/`.
- [ ] `internal/kms` has both in-memory and disk-backed ed25519 Signers, passing tests.
- [ ] **Key rotation tests pass** (R2 §8): N-of-M verification, rotation transition, post-removal rejection.
- [ ] `internal/sign` canonicalization is deterministic across map ordering; `SignSpec`/`VerifySpec` round-trip green.
- [ ] Validating webhook rejects VNICs missing `tenant-isolation` in requirements.
- [ ] **NetworkIntent validator** rejects unknown SKUs (catalog lookup at admission).
- [ ] **DPUCapability validator** rejects manifests missing `tenant-isolation` or with an unknown vendor (R2 §3 invariant).
- [ ] Signing webhook writes a valid signature on admission, verifiable via `sign.VerifySpec`.
- [ ] Golden-file test pins VNIC CRD schema invariants.
- [ ] E2E test (`make e2e`) runs green against a kind cluster with the webhook deployed.
- [ ] `hack/demo-subsystem-1.sh` runs end-to-end cleanly.

Once green, the Subsystem 2 plan can be written against real `api/ir/v1.IRObjectSpec`, real `kms.Signer`, and a known webhook contract.

---

## Revision history

**R2 (2026-04-15, post eng-review):**
- **Finding #1 fix:** Merged old Task 21 (server scaffold) and Task 22 (handlers) into one Task 21 so every commit builds green. `git bisect` now works.
- **Finding #3 fix:** `NetworkIntentValidator` now takes a `SKULookup` interface and rejects unknown SKUs at admission. Webhook binary wires a client-backed `K8sSKULookup`.
- **Finding #4 fix:** New Task 19b adds `DPUCapabilityValidator` enforcing vendor enum + `tenant-isolation` feature + SPIFFE ID. Manifests register the new endpoint.
- **Finding #8 fix:** Task 14 adds three key-rotation tests and a `RemoveKey` method on the memory signer covering R2 §8's N-of-M rotation semantics.

Deferred findings (acknowledged, not blocking):
- #2 (`specOf` maintenance bomb via a `SpecContainer` interface) — fold into a follow-up cleanup once all 9 IR kinds land.
- #5 (RFC 8785 canonical JSON library) — today's impl passes tests; adopt library before cloud KMS ships.
- #6 (structural pre-check in mutator) — defer; KMS cost trivial at v1 scale.
- #7 (admission error taxonomy) — defer; revisit if we see real error-text leaks.
- #9 (table-driven mutator test across all IR kinds) — add once all 9 kinds are defined.
- #10 (kind-setup completeness) — add to follow-up hack/ script once a first webhook Docker build exists.

## Open items deliberately deferred

- **Cloud KMS backend** — local-dev signer is sufficient for v1 development; AWS/GCP/Vault wiring is a follow-up within Subsystem 1 before production, not blocking Subsystem 2.
- **Webhook cert management** — the demo script assumes dev certs; production wiring (cert-manager or equivalent) is a cluster-ops concern, not schema.
- **`SigningKeyBundle` publication controller** — populating the CR from KMS state is part of Subsystem 1 before Subsystem 6 (agents need to read it), but can follow initial webhook completion. Track as a follow-up issue.
- **CRD conversion webhooks** — only needed once we introduce `v1beta2` or `v2`. Scaffold when R2 spec says the IR shape needs to change.
