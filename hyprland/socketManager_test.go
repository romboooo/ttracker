package hyprland

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindInstanceDirUsesOnlyActiveInstance(t *testing.T) {
	runtimeDir := t.TempDir()
	instanceDir := filepath.Join(runtimeDir, "hypr", "session-one")
	if err := os.MkdirAll(instanceDir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, socket := range []string{".socket.sock", ".socket2.sock"} {
		if err := os.WriteFile(filepath.Join(instanceDir, socket), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}

	got, err := findInstanceDir(runtimeDir, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != instanceDir {
		t.Fatalf("instance directory = %q, want %q", got, instanceDir)
	}
}

func TestFindInstanceDirRequiresExplicitSignatureWhenAmbiguous(t *testing.T) {
	runtimeDir := t.TempDir()
	for _, name := range []string{"session-one", "session-two"} {
		instanceDir := filepath.Join(runtimeDir, "hypr", name)
		if err := os.MkdirAll(instanceDir, 0700); err != nil {
			t.Fatal(err)
		}
		for _, socket := range []string{".socket.sock", ".socket2.sock"} {
			if err := os.WriteFile(filepath.Join(instanceDir, socket), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}

	_, err := findInstanceDir(runtimeDir, "")
	if err == nil || !strings.Contains(err.Error(), "found 2 active Hyprland instances") {
		t.Fatalf("error = %v, want ambiguity error", err)
	}
}

func TestFindInstanceDirHonorsExplicitSignature(t *testing.T) {
	got, err := findInstanceDir("/run/user/1000", "chosen-session")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("/run/user/1000", "hypr", "chosen-session")
	if got != want {
		t.Fatalf("instance directory = %q, want %q", got, want)
	}
}
