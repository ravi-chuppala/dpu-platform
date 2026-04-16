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

// IRObjectSpec is the common envelope every IR kind embeds. It carries the
// tenant-isolation field, scheduler hints, and signing material.
type IRObjectSpec struct {
	// TenantID is a first-class field; translators map it to HW isolation primitives.
	// +kubebuilder:validation:MinLength=1
	TenantID string `json:"tenantID"`

	// Requirements the placement scheduler uses to pick a DPU.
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

	// OPIHandles is set when the agent used the OPI south-bound path.
	// +optional
	OPIHandles map[string]string `json:"opiHandles,omitempty"`
}
