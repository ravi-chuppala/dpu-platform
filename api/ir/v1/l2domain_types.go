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

// IRSpec returns a pointer to the embedded IRObjectSpec.
func (l *L2Domain) IRSpec() *IRObjectSpec { return &l.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type L2DomainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []L2Domain `json:"items"`
}

func init() {
	SchemeBuilder.Register(&L2Domain{}, &L2DomainList{})
}
