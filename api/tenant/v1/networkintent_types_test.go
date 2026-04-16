package v1_test

import (
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestNetworkIntentFieldPreservation(t *testing.T) {
	params := &apiextv1.JSON{Raw: []byte(`{"bandwidthMbps":1000}`)}
	ni := tenantv1.NetworkIntent{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web-net",
			Namespace: "tenant-abc",
		},
		Spec: tenantv1.NetworkIntentSpec{
			SKU:        "network-std",
			Region:     "us-west-1",
			Parameters: params,
		},
	}

	if got, want := ni.Namespace, "tenant-abc"; got != want {
		t.Errorf("Namespace = %q, want %q", got, want)
	}
	if got, want := ni.Spec.SKU, "network-std"; got != want {
		t.Errorf("Spec.SKU = %q, want %q", got, want)
	}
	if got, want := ni.Spec.Region, "us-west-1"; got != want {
		t.Errorf("Spec.Region = %q, want %q", got, want)
	}
	if ni.Spec.Parameters == nil {
		t.Fatalf("Spec.Parameters is nil, want pointer preserved")
	}
	if got, want := string(ni.Spec.Parameters.Raw), `{"bandwidthMbps":1000}`; got != want {
		t.Errorf("Spec.Parameters.Raw = %q, want %q", got, want)
	}
}

func TestNetworkIntentSchemeRegistration(t *testing.T) {
	if !hasKind(t, "NetworkIntent") {
		t.Fatalf("NetworkIntent kind not registered in tenant/v1 scheme")
	}
	if !hasKind(t, "NetworkIntentList") {
		t.Fatalf("NetworkIntentList kind not registered in tenant/v1 scheme")
	}
}

func TestNetworkIntentStatusRoundTrip(t *testing.T) {
	ni := tenantv1.NetworkIntent{
		Status: tenantv1.NetworkIntentStatus{
			Phase: "Ready",
			Conditions: []metav1.Condition{
				{
					Type:    "Ready",
					Status:  metav1.ConditionTrue,
					Reason:  "Reconciled",
					Message: "all IR objects emitted",
				},
			},
		},
	}

	if got, want := ni.Status.Phase, "Ready"; got != want {
		t.Errorf("Status.Phase = %q, want %q", got, want)
	}
	if len(ni.Status.Conditions) != 1 {
		t.Fatalf("Status.Conditions len = %d, want 1", len(ni.Status.Conditions))
	}
	c := ni.Status.Conditions[0]
	if c.Type != "Ready" || c.Status != metav1.ConditionTrue || c.Reason != "Reconciled" {
		t.Errorf("Status.Conditions[0] = %+v, unexpected", c)
	}
}
