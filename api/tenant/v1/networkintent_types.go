package v1

import (
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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
