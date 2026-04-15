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

// IRSpec returns a pointer to the embedded IRObjectSpec.
func (r *RouteTable) IRSpec() *IRObjectSpec { return &r.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type RouteTableList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RouteTable `json:"items"`
}

func init() { SchemeBuilder.Register(&RouteTable{}, &RouteTableList{}) }
