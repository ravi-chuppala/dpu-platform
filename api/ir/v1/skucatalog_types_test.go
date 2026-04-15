package v1_test

import (
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSKUCatalog_FieldPreservation(t *testing.T) {
	cat := irv1.SKUCatalog{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
		Spec: irv1.SKUCatalogSpec{
			SKUs: []irv1.SKUEntry{
				{
					Name:             "network-std",
					RequiredFeatures: []string{"ovs-offload"},
					ParameterSchema:  apiextv1.JSON{Raw: []byte(`{"type":"object"}`)},
					RecipeRef:        "recipes/network-std@v1",
				},
				{
					Name:             "storage-hi",
					RequiredFeatures: []string{"nvme-tcp", "rdma"},
					ParameterSchema:  apiextv1.JSON{Raw: []byte(`{"type":"object"}`)},
					RecipeRef:        "recipes/storage-hi@v2",
				},
			},
		},
	}

	if len(cat.Spec.SKUs) != 2 {
		t.Fatalf("expected 2 SKUs, got %d", len(cat.Spec.SKUs))
	}

	if cat.Spec.SKUs[0].Name != "network-std" {
		t.Errorf("sku[0].Name = %q, want %q", cat.Spec.SKUs[0].Name, "network-std")
	}
	if len(cat.Spec.SKUs[0].RequiredFeatures) != 1 || cat.Spec.SKUs[0].RequiredFeatures[0] != "ovs-offload" {
		t.Errorf("sku[0].RequiredFeatures = %v", cat.Spec.SKUs[0].RequiredFeatures)
	}
	if cat.Spec.SKUs[0].RecipeRef != "recipes/network-std@v1" {
		t.Errorf("sku[0].RecipeRef = %q", cat.Spec.SKUs[0].RecipeRef)
	}

	if cat.Spec.SKUs[1].Name != "storage-hi" {
		t.Errorf("sku[1].Name = %q, want %q", cat.Spec.SKUs[1].Name, "storage-hi")
	}
	if len(cat.Spec.SKUs[1].RequiredFeatures) != 2 {
		t.Errorf("sku[1].RequiredFeatures len = %d, want 2", len(cat.Spec.SKUs[1].RequiredFeatures))
	}
	if cat.Spec.SKUs[1].RecipeRef != "recipes/storage-hi@v2" {
		t.Errorf("sku[1].RecipeRef = %q", cat.Spec.SKUs[1].RecipeRef)
	}
}

func TestSKUCatalog_ParameterSchemaPresent(t *testing.T) {
	cat := irv1.SKUCatalog{
		Spec: irv1.SKUCatalogSpec{
			SKUs: []irv1.SKUEntry{
				{
					Name:             "a",
					RequiredFeatures: []string{"x"},
					ParameterSchema:  apiextv1.JSON{Raw: []byte(`{"type":"object"}`)},
					RecipeRef:        "r1",
				},
				{
					Name:             "b",
					RequiredFeatures: []string{"y"},
					ParameterSchema:  apiextv1.JSON{},
					RecipeRef:        "r2",
				},
			},
		},
	}

	// Entry 0: non-empty Raw bytes. Entry 1: zero-value (Raw is nil).
	if cat.Spec.SKUs[0].ParameterSchema.Raw == nil {
		t.Errorf("sku[0].ParameterSchema.Raw is nil, want non-nil")
	}
	if cat.Spec.SKUs[1].ParameterSchema.Raw != nil {
		t.Errorf("sku[1].ParameterSchema.Raw = %s, want nil (zero value)", cat.Spec.SKUs[1].ParameterSchema.Raw)
	}
}

func TestSKUCatalog_SchemeRegistration(t *testing.T) {
	if !hasKind(t, "SKUCatalog") {
		t.Fatalf("SKUCatalog not registered in ir/v1 scheme")
	}
}
