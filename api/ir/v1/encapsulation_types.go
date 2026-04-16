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

// IRSpec returns a pointer to the embedded IRObjectSpec.
func (e *Encapsulation) IRSpec() *IRObjectSpec { return &e.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type EncapsulationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Encapsulation `json:"items"`
}

func init() { SchemeBuilder.Register(&Encapsulation{}, &EncapsulationList{}) }
