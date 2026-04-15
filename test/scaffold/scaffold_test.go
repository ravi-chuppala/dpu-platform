// Package scaffold_test asserts the Subsystem 1 repo skeleton is correct.
// These tests fail loudly if someone deletes load-bearing scaffolding, and
// catch regressions when Task 1 is revisited.
package scaffold_test

import (
	"os"
	"os/exec"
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

func TestToolsPackageImportsControllerGen(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "tools", "tools.go"))
	if err != nil {
		t.Fatalf("read tools/tools.go: %v", err)
	}
	if !strings.Contains(string(data), "sigs.k8s.io/controller-tools/cmd/controller-gen") {
		t.Fatalf("tools.go must blank-import controller-gen:\n%s", data)
	}
	if !strings.Contains(string(data), "//go:build tools") {
		t.Fatalf("tools.go must use the 'tools' build tag to avoid leaking into production builds")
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

// TestMakeFmtVetPasses is the functional smoke test: the scaffolding isn't
// real until `make fmt vet` actually runs clean on a fresh checkout.
func TestMakeFmtVetPasses(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.Command("make", "fmt", "vet")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make fmt vet failed: %v\n---output---\n%s", err, out)
	}
}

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
