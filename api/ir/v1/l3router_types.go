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

// IRSpec returns a pointer to the embedded IRObjectSpec.
func (r *L3Router) IRSpec() *IRObjectSpec { return &r.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type L3RouterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []L3Router `json:"items"`
}

func init() { SchemeBuilder.Register(&L3Router{}, &L3RouterList{}) }
