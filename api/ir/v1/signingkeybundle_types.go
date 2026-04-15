package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type SigningKey struct {
	// KeyID uniquely identifies this key in the bundle.
	// +kubebuilder:validation:MinLength=1
	KeyID string `json:"keyID"`

	// PublicKey is the base64-encoded ed25519 public key (32 bytes).
	PublicKey string `json:"publicKey"`

	// NotBefore is the UTC time from which this key is trusted.
	NotBefore metav1.Time `json:"notBefore"`

	// NotAfter is the UTC time after which this key is no longer trusted.
	// +optional
	NotAfter *metav1.Time `json:"notAfter,omitempty"`
}

type SigningKeyBundleSpec struct {
	// ActiveKeyID is the key currently used to sign new IR.
	ActiveKeyID string `json:"activeKeyID"`

	// Keys are all publicly trusted keys (N-of-M during rotation; min 1).
	// +kubebuilder:validation:MinItems=1
	Keys []SigningKey `json:"keys"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Active",type=string,JSONPath=`.spec.activeKeyID`
type SigningKeyBundle struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SigningKeyBundleSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true
type SigningKeyBundleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SigningKeyBundle `json:"items"`
}

func init() { SchemeBuilder.Register(&SigningKeyBundle{}, &SigningKeyBundleList{}) }
