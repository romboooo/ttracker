package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIconIndexPrefersStartupWMClassAndUsesExactFilenameFallback(t *testing.T) {
	dir := t.TempDir()
	writeDesktopEntry(t, dir, "kitty.desktop", "[Desktop Entry]\nType=Application\nName=Kitty\nIcon=filename-icon\n")
	writeDesktopEntry(t, dir, "terminal.desktop", "[Desktop Entry]\nType=Application\nName=Terminal\nStartupWMClass=KiTtY\nIcon=wmclass-icon\n")
	writeDesktopEntry(t, dir, "kitty-extra.desktop", "[Desktop Entry]\nType=Application\nName=Kitty Extra\nIcon=filename-icon\n")

	index := buildIconIndex([]string{dir})
	if got, ok := index.iconNameForClass("kitty"); !ok || got != "wmclass-icon" {
		t.Errorf("iconNameForClass(kitty) = %q, %v; want wmclass-icon, true", got, ok)
	}
	if got, ok := index.iconNameForClass("kitty-extra"); !ok || got != "filename-icon" {
		t.Errorf("exact filename fallback = %q, %v; want filename-icon, true", got, ok)
	}
	if got, ok := index.iconNameForClass("kitty-ex"); ok || got != "" {
		t.Errorf("partial filename match = %q, %v; want empty, false", got, ok)
	}
}

func TestIconIndexIgnoresKeysOutsideDesktopEntryGroup(t *testing.T) {
	dir := t.TempDir()
	writeDesktopEntry(t, dir, "no-icon.desktop", "[Other]\nStartupWMClass=missing\nIcon=wrong\n[Desktop Entry]\nName=No icon\n")

	index := buildIconIndex([]string{dir})
	if _, ok := index.iconNameForClass("missing"); ok {
		t.Fatal("icon found using keys outside the Desktop Entry group")
	}
}

func writeDesktopEntry(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
