package v1_test

import (
	"encoding/json"
	"testing"

	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSecurityIntentFieldPreservation(t *testing.T) {
	params := &apiextv1.JSON{Raw: []byte(`{"allowCIDRs":["10.0.0.0/8"]}`)}
	in := &tenantv1.SecurityIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "si-1", Namespace: "tenant-abc"},
		Spec: tenantv1.SecurityIntentSpec{
			SKU:        "security-std",
			Region:     "us-east-1",
			Parameters: params,
		},
	}

	if in.Namespace != "tenant-abc" {
		t.Fatalf("namespace not preserved: got %q", in.Namespace)
	}
	if in.Spec.SKU != "security-std" {
		t.Fatalf("SKU not preserved: got %q", in.Spec.SKU)
	}
	if in.Spec.Region != "us-east-1" {
		t.Fatalf("Region not preserved: got %q", in.Spec.Region)
	}
	if in.Spec.Parameters == nil {
		t.Fatal("Parameters pointer lost (nil)")
	}
	if string(in.Spec.Parameters.Raw) != `{"allowCIDRs":["10.0.0.0/8"]}` {
		t.Fatalf("Parameters.Raw not preserved: got %s", string(in.Spec.Parameters.Raw))
	}
}

func TestSecurityIntentSchemeRegistered(t *testing.T) {
	if !hasKind(t, "SecurityIntent") {
		t.Fatal("SecurityIntent kind not registered in tenant/v1 scheme")
	}
	if !hasKind(t, "SecurityIntentList") {
		t.Fatal("SecurityIntentList kind not registered in tenant/v1 scheme")
	}
}

func TestSecurityIntentStatusRoundTrip(t *testing.T) {
	orig := &tenantv1.SecurityIntent{
		ObjectMeta: metav1.ObjectMeta{Name: "si-2", Namespace: "tenant-abc"},
		Spec: tenantv1.SecurityIntentSpec{
			SKU:    "security-std",
			Region: "us-west-2",
		},
		Status: tenantv1.SecurityIntentStatus{
			Phase:             "Ready",
			Reason:            "all-good",
			ObservedIRObjects: []string{"firewallpolicy/fp-1", "firewallbinding/fb-1"},
			Conditions: []metav1.Condition{{
				Type:    "Ready",
				Status:  metav1.ConditionTrue,
				Reason:  "Done",
				Message: "ok",
			}},
		},
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got tenantv1.SecurityIntent
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.Status.Phase != "Ready" {
		t.Fatalf("Phase lost: got %q", got.Status.Phase)
	}
	if got.Status.Reason != "all-good" {
		t.Fatalf("Reason lost: got %q", got.Status.Reason)
	}
	if len(got.Status.ObservedIRObjects) != 2 ||
		got.Status.ObservedIRObjects[0] != "firewallpolicy/fp-1" ||
		got.Status.ObservedIRObjects[1] != "firewallbinding/fb-1" {
		t.Fatalf("ObservedIRObjects lost: got %v", got.Status.ObservedIRObjects)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "Ready" {
		t.Fatalf("Conditions lost: got %v", got.Status.Conditions)
	}
}
