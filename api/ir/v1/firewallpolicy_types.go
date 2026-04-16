package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// FirewallRule is a single L3/L4 filter entry within a FirewallPolicy.
type FirewallRule struct {
	// Priority orders rule evaluation; lower numbers are evaluated first.
	// +kubebuilder:validation:Minimum=1
	Priority int32 `json:"priority"`

	// Protocol is the L4 protocol name.
	// +kubebuilder:validation:Enum=tcp;udp;icmp;any
	Protocol string `json:"protocol"`

	// SourceCIDR is the source address range in CIDR form.
	// +optional
	SourceCIDR string `json:"sourceCIDR,omitempty"`

	// DestinationCIDR is the destination address range in CIDR form.
	// +optional
	DestinationCIDR string `json:"destinationCIDR,omitempty"`

	// SourcePort is the source port or port range.
	// +optional
	SourcePort string `json:"sourcePort,omitempty"`

	// DestinationPort is the destination port or port range.
	// +optional
	DestinationPort string `json:"destinationPort,omitempty"`

	// Action is the verdict applied when the rule matches.
	// +kubebuilder:validation:Enum=allow;deny;log
	Action string `json:"action"`
}

// FirewallPolicySpec declares an ordered list of L3/L4 firewall rules.
type FirewallPolicySpec struct {
	IRObjectSpec `json:",inline"`

	// Rules is the ordered list of firewall rules that make up this policy.
	// +kubebuilder:validation:MinItems=1
	Rules []FirewallRule `json:"rules"`

	// Stateful indicates whether connection tracking is enabled for this policy.
	Stateful bool `json:"stateful"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
type FirewallPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   FirewallPolicySpec `json:"spec,omitempty"`
	Status IRObjectStatus     `json:"status,omitempty"`
}

// IRSpec returns a pointer to the embedded IRObjectSpec.
// Implements the spec-accessor contract used by admission webhooks.
func (p *FirewallPolicy) IRSpec() *IRObjectSpec { return &p.Spec.IRObjectSpec }

// +kubebuilder:object:root=true
type FirewallPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FirewallPolicy `json:"items"`
}

func init() { SchemeBuilder.Register(&FirewallPolicy{}, &FirewallPolicyList{}) }
