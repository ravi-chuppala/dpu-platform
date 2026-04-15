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
