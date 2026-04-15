package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// MACsecLinkSpec declares MACsec encryption on a VNIC.
type MACsecLinkSpec struct {
	IRObjectSpec `json:",inline"`

	// AttachVNIC names the VNIC to apply MACsec to.
	AttachVNIC string `json:"attachVNIC"`

	// +kubebuilder:validation:Enum=gcm-aes-128;gcm-aes-256;gcm-aes-xpn-128;gcm-aes-xpn-256
	CipherSuite string `json:"cipherSuite"`

	// CAKRef names the Connectivity Association Key secret in KMS.
	CAKRef string `json:"cakRef"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type MACsecLink struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              MACsecLinkSpec `json:"spec,omitempty"`
	Status            IRObjectStatus `json:"status,omitempty"`
}

// IRSpec returns a pointer to the embedded IRObjectSpec.
// Implements the spec-accessor contract used by admission webhooks.
func (m *MACsecLink) IRSpec() *IRObjectSpec { return &m.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type MACsecLinkList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MACsecLink `json:"items"`
}

func init() { SchemeBuilder.Register(&MACsecLink{}, &MACsecLinkList{}) }
