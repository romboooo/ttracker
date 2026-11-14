package hyprland

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const NETWORK_NAME = "unix"

func ConnectEvents() (net.Conn, error) {
	_, eventSocket, err := socketPaths()
	if err != nil {
		return nil, err
	}

	conn, err := net.Dial("unix", eventSocket)
	if err != nil {
		return nil, fmt.Errorf("connect to Hyprland event socket %q: %w", eventSocket, err)
	}

	return conn, nil
}

func GetActiveClass() (string, error) {
	socketPath, _, err := socketPaths()
	if err != nil {
		return "", err
	}
	timeout := 2 * time.Second
	conn, err := net.DialTimeout(NETWORK_NAME, socketPath, timeout)

	if err != nil {
		return "", fmt.Errorf("connect to Hyprland control socket %q: %w", socketPath, err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return "", fmt.Errorf("%s %v\n", "Connection error: ", err)
	}
	command := "/activewindow"

	_, err = conn.Write([]byte(command))

	if err != nil {
		return "", fmt.Errorf("%s %v", "Error with writing a command to socket: ", err)
	}

	var response bytes.Buffer
	_, err = io.Copy(&response, conn)
	if err != nil {
		return "", fmt.Errorf("Failed to read from socket: %v", err)
	}

	scanner := bufio.NewScanner(&response)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "class: ") {
			return strings.TrimPrefix(line, "class: "), nil
		}
	}

	return "", fmt.Errorf("property 'class' not found in hyprland response")
}

func socketPaths() (string, string, error) {
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return "", "", fmt.Errorf("XDG_RUNTIME_DIR is not set; make sure this process runs in the Hyprland session")
	}

	instanceDir, err := findInstanceDir(runtimeDir, os.Getenv("HYPRLAND_INSTANCE_SIGNATURE"))
	if err != nil {
		return "", "", err
	}
	return filepath.Join(instanceDir, ".socket.sock"), filepath.Join(instanceDir, ".socket2.sock"), nil
}

func findInstanceDir(runtimeDir, instanceSig string) (string, error) {
	hyprDir := filepath.Join(runtimeDir, "hypr")
	if instanceSig != "" {
		return filepath.Join(hyprDir, instanceSig), nil
	}

	entries, err := os.ReadDir(hyprDir)
	if err != nil {
		return "", fmt.Errorf("HYPRLAND_INSTANCE_SIGNATURE is not set and cannot read Hyprland sockets in %q: %w", hyprDir, err)
	}

	var instances []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		instanceDir := filepath.Join(hyprDir, entry.Name())
		if fileExists(filepath.Join(instanceDir, ".socket.sock")) && fileExists(filepath.Join(instanceDir, ".socket2.sock")) {
			instances = append(instances, instanceDir)
		}
	}

	switch len(instances) {
	case 0:
		return "", fmt.Errorf("HYPRLAND_INSTANCE_SIGNATURE is not set and no active Hyprland sockets were found in %q", hyprDir)
	case 1:
		return instances[0], nil
	default:
		return "", fmt.Errorf("HYPRLAND_INSTANCE_SIGNATURE is not set and found %d active Hyprland instances; set it explicitly", len(instances))
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func ParseActiveWindow(line string) (string, bool) {
	data, found := strings.CutPrefix(line, "activewindow>>")
	if !found {
		return "", false
	}

	class, _, found := strings.Cut(data, ",")
	if !found {
		return "", false
	}

	return class, true
}
