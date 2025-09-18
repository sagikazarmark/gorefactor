package module

import (
	"os/exec"
	"testing"
)

func TestFindModuleRoot(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		goMod := t.TempDir()

		t.Chdir(goMod)

		err := exec.Command("go", "mod", "init", "github.com/example/project").Run()
		if err != nil {
			t.Fatal(err)
		}

		root, err := FindModuleRoot()
		if err != nil {
			t.Fatal(err)
		}

		if root.Name() != goMod {
			t.Fatalf("expected %s, got %s", goMod, root.Name())
		}
	})

	t.Run("EmptyDir", func(t *testing.T) {
		goMod := t.TempDir()

		t.Chdir(goMod)

		_, err := FindModuleRoot()
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
