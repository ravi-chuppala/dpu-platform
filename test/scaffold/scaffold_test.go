// Package scaffold_test asserts the Subsystem 1 repo skeleton is correct.
// These tests fail loudly if someone deletes load-bearing scaffolding, and
// catch regressions when Task 1 is revisited.
package scaffold_test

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

func TestGoModHasCorrectModulePath(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(data), "module github.com/dpu-platform/platform") {
		t.Fatalf("go.mod module path wrong:\n%s", data)
	}
}

// Since Go 1.24, we use go.mod's `tool` directive to pin controller-gen.
// Verify it's present rather than the deprecated tools.go build-tag pattern.
func TestGoModPinsControllerGenAsTool(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(data), "tool sigs.k8s.io/controller-tools/cmd/controller-gen") {
		t.Fatalf("go.mod must pin controller-gen via the 'tool' directive:\n%s", data)
	}
}

func TestMakefileExistsAndDefinesRequiredTargets(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	required := []string{
		".PHONY: generate",
		".PHONY: manifests",
		".PHONY: test",
		".PHONY: fmt",
		".PHONY: vet",
		".PHONY: build",
	}
	content := string(data)
	for _, target := range required {
		if !strings.Contains(content, target) {
			t.Errorf("Makefile missing %q", target)
		}
	}
}

// `make fmt vet` is verified in CI, not as a unit test. Shelling out to make
// every `go test ./...` invocation costs ~10s and runs `go fmt` as a side
// effect of testing, which can mutate files mid-run on some CI setups.

func TestGitIgnoreExcludesBuildOutputs(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	content := string(data)
	mustIgnore := []string{"bin/", "*.test", "coverage.out"}
	for _, pat := range mustIgnore {
		if !strings.Contains(content, pat) {
			t.Errorf(".gitignore missing pattern %q", pat)
		}
	}
}
