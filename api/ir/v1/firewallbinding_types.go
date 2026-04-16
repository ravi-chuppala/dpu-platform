package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// FirewallBindingSpec attaches a FirewallPolicy to a VNIC or L2Domain target.
type FirewallBindingSpec struct {
	IRObjectSpec `json:",inline"`

	// PolicyRef is a FirewallPolicy by name.
	PolicyRef string `json:"policyRef"`

	// TargetKind is "VNIC" or "L2Domain".
	// +kubebuilder:validation:Enum=VNIC;L2Domain
	TargetKind string `json:"targetKind"`

	// TargetRef is the name of the target object.
	TargetRef string `json:"targetRef"`

	// Direction indicates which traffic direction the policy applies to.
	// +kubebuilder:validation:Enum=ingress;egress;both
	Direction string `json:"direction"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type FirewallBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   FirewallBindingSpec `json:"spec,omitempty"`
	Status IRObjectStatus      `json:"status,omitempty"`
}

// IRSpec returns a pointer to the embedded IRObjectSpec.
// Implements the spec-accessor contract used by admission webhooks.
func (b *FirewallBinding) IRSpec() *IRObjectSpec { return &b.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type FirewallBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FirewallBinding `json:"items"`
}

func init() { SchemeBuilder.Register(&FirewallBinding{}, &FirewallBindingList{}) }
