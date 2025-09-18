package module

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FindModuleRoot returns the root directory of the current Go module.
func FindModuleRoot() (*os.Root, error) {
	cmd := exec.Command("go", "env", "GOMOD")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("'go env GOMOD': %w", err)
	}

	gomodPath := strings.TrimSpace(string(output))
	if gomodPath == "" {
		return nil, fmt.Errorf("not in a Go module (GOMOD is empty)")
	}

	if gomodPath == "/dev/null" || gomodPath == "NUL" {
		return nil, fmt.Errorf("not in a Go module (GOMOD is %s)", gomodPath)
	}

	return os.OpenRoot(filepath.Dir(gomodPath))
}
