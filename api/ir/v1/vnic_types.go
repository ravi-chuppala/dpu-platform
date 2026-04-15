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

// IRSpec returns a pointer to the embedded IRObjectSpec.
// Implements the spec-accessor contract used by admission webhooks.
func (v *VNIC) IRSpec() *IRObjectSpec { return &v.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type VNICList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VNIC `json:"items"`
}

func init() {
	SchemeBuilder.Register(&VNIC{}, &VNICList{})
}
