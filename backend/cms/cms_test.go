package cms_test

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAnExternalExtensionModuleBuildsWithTheCore(t *testing.T) {
	dir, err := filepath.Abs("../tests/fixtures/client")
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "client")

	cmd := exec.Command("go", "build", "-o", output, ".")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building the client extension failed: %v\n%s", err, out)
	}
}
