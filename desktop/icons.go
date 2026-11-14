package desktop

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type iconIndex struct {
	byWMClass  map[string]string
	byFileName map[string]string
}

var (
	iconIndexOnce sync.Once
	cachedIcons   iconIndex
)

func IconNameForClass(class string) (string, bool) {
	query := normalize(class)
	if query == "" {
		return "", false
	}

	iconIndexOnce.Do(func() {
		cachedIcons = buildIconIndex(applicationDirs())
	})
	return cachedIcons.iconNameForClass(query)
}

func (index iconIndex) iconNameForClass(class string) (string, bool) {
	query := normalize(class)
	if query == "" {
		return "", false
	}
	if icon, ok := index.byWMClass[query]; ok {
		return icon, true
	}
	icon, ok := index.byFileName[query]
	return icon, ok
}

func buildIconIndex(dirs []string) iconIndex {
	index := iconIndex{
		byWMClass:  make(map[string]string),
		byFileName: make(map[string]string),
	}

	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".desktop") {
				return nil
			}

			icon, startupWMClass, err := readDesktopEntry(path)
			if err != nil || icon == "" {
				return nil
			}

			wmClass := normalize(startupWMClass)
			if wmClass != "" {
				if _, exists := index.byWMClass[wmClass]; !exists {
					index.byWMClass[wmClass] = icon
				}
			}

			fileName := normalize(strings.TrimSuffix(strings.ToLower(entry.Name()), ".desktop"))
			if _, exists := index.byFileName[fileName]; !exists {
				index.byFileName[fileName] = icon
			}
			return nil
		})
	}
	return index
}

func applicationDirs() []string {
	var dirs []string
	homeDir, _ := os.UserHomeDir()

	dataHome := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dataHome) && homeDir != "" {
		dataHome = filepath.Join(homeDir, ".local", "share")
	}
	if filepath.IsAbs(dataHome) {
		dirs = append(dirs, filepath.Join(dataHome, "applications"))
	}
	if homeDir != "" {
		dirs = append(dirs, filepath.Join(homeDir, ".local", "share", "flatpak", "exports", "share", "applications"))
	}

	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for _, dataDir := range filepath.SplitList(dataDirs) {
		if filepath.IsAbs(dataDir) {
			dirs = append(dirs, filepath.Join(dataDir, "applications"))
		}
	}

	dirs = append(dirs,
		"/var/lib/flatpak/exports/share/applications",
		"/var/lib/snapd/desktop/applications",
	)

	seen := make(map[string]struct{}, len(dirs))
	uniqueDirs := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if _, ok := seen[dir]; ok {
			continue
		}
		seen[dir] = struct{}{}
		uniqueDirs = append(uniqueDirs, dir)
	}
	return uniqueDirs
}

func readDesktopEntry(path string) (icon, startupWMClass string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	var inDesktopEntry bool
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if line == "[Desktop Entry]" {
				inDesktopEntry = true
				continue
			}
			if inDesktopEntry {
				break
			}
			continue
		}
		if !inDesktopEntry {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "Icon":
			icon = value
		case "StartupWMClass":
			startupWMClass = value
		}
	}
	if err := scanner.Err(); err != nil {
		return "", "", err
	}
	return icon, startupWMClass, nil
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
