package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// IPsecSA is a security association for one direction of an IPsec tunnel.
type IPsecSA struct {
	// +kubebuilder:validation:Enum=aes-gcm-128;aes-gcm-256;chacha20-poly1305
	Cipher string `json:"cipher"`

	// KeyRef names a secret in KMS.
	KeyRef string `json:"keyRef"`

	// +kubebuilder:validation:Minimum=1
	SPI int64 `json:"spi"`
}

// IPsecTunnelSpec declares an IPsec tunnel between two endpoints.
type IPsecTunnelSpec struct {
	IRObjectSpec `json:",inline"`

	LocalEndpoint  string  `json:"localEndpoint"`
	RemoteEndpoint string  `json:"remoteEndpoint"`
	Inbound        IPsecSA `json:"inbound"`
	Outbound       IPsecSA `json:"outbound"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type IPsecTunnel struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              IPsecTunnelSpec `json:"spec,omitempty"`
	Status            IRObjectStatus  `json:"status,omitempty"`
}

// IRSpec returns a pointer to the embedded IRObjectSpec.
// Implements the spec-accessor contract used by admission webhooks.
func (t *IPsecTunnel) IRSpec() *IRObjectSpec { return &t.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type IPsecTunnelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IPsecTunnel `json:"items"`
}

func init() { SchemeBuilder.Register(&IPsecTunnel{}, &IPsecTunnelList{}) }
