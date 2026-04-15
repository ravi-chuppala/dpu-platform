package v1

import (
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type SKUEntry struct {
	// Name is the tenant-visible SKU (e.g., "network-std").
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// RequiredFeatures capability names a DPU must have to host this SKU.
	// +kubebuilder:validation:MinItems=1
	RequiredFeatures []string `json:"requiredFeatures"`

	// ParameterSchema is an opaque JSON Schema describing accepted tenant
	// parameters. Held as raw JSON because embedding apiextv1.JSONSchemaProps
	// directly causes controller-gen to recurse into upstream types and fail.
	// Validated against at admission time (see internal/webhook/validating).
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	ParameterSchema apiextv1.JSON `json:"parameterSchema"`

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
