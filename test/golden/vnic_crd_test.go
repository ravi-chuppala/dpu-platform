// Package golden_test pins the generated VNIC CRD manifest against a list of
// required substrings. This is a structural regression test, not a byte-exact
// golden file - it fails loudly when kubebuilder markers drift or when
// schema fields are accidentally removed.
package golden_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repoRoot walks up from this test file to find the module root (where go.mod lives).
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatalf("could not locate go.mod above %s", file)
	return ""
}

// TestVNICCRDContainsRequiredStrings asserts that the generated VNIC CRD
// manifest contains a fixed list of load-bearing substrings. If any of these
// disappear, schema drift has occurred and this test should fail loudly
// rather than silently accept the regression.
func TestVNICCRDContainsRequiredStrings(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "config", "crd", "bases", "ir.dpu.platform_vnics.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read CRD manifest %s: %v", path, err)
	}
	content := string(data)

	required := []string{
		"kind: CustomResourceDefinition",
		"group: ir.dpu.platform",
		"kind: VNIC",
		"scope: Cluster",
		"tenantID",
		"macAddress",
		"attachPoint",
		"requirements",
		"features",
	}
	for _, want := range required {
		if !strings.Contains(content, want) {
			t.Errorf("VNIC CRD manifest missing required substring %q", want)
		}
	}
}
