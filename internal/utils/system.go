package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// OSInfo holds operating system information
type OSInfo struct {
	Name        string
	Version     string
	ID          string
	IDLike      string
	Arch        string
	PkgManager  string
}

// DetectOS detects the operating system and returns OSInfo
func DetectOS() (*OSInfo, error) {
	info := &OSInfo{
		Arch: runtime.GOARCH,
	}

	// Read /etc/os-release
	file, err := os.Open("/etc/os-release")
	if err != nil {
		return nil, fmt.Errorf("failed to read /etc/os-release: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := strings.Trim(parts[1], "\"")

		switch key {
		case "NAME":
			info.Name = value
		case "VERSION_ID":
			info.Version = value
		case "ID":
			info.ID = strings.ToLower(value)
		case "ID_LIKE":
			info.IDLike = strings.ToLower(value)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading /etc/os-release: %w", err)
	}

	// Determine package manager
	info.PkgManager = detectPackageManager(info.ID, info.IDLike)

	return info, nil
}

func detectPackageManager(id, idLike string) string {
	// Check for DNF first (newer RHEL-based systems)
	if commandExists("dnf") && (strings.Contains(id, "rhel") || 
		strings.Contains(id, "centos") || 
		strings.Contains(id, "rocky") || 
		strings.Contains(id, "alma") ||
		strings.Contains(idLike, "rhel") ||
		strings.Contains(idLike, "fedora")) {
		return "dnf"
	}

	// Check for YUM (older RHEL-based systems)
	if commandExists("yum") && (strings.Contains(id, "rhel") || 
		strings.Contains(id, "centos") ||
		strings.Contains(idLike, "rhel")) {
		return "yum"
	}

	// Check for APT (Debian-based systems)
	if commandExists("apt-get") && (strings.Contains(id, "ubuntu") || 
		strings.Contains(id, "debian") ||
		strings.Contains(idLike, "debian")) {
		return "apt"
	}

	return "unknown"
}

// commandExists checks if a command exists in PATH
func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// IsRoot checks if the current user is root
func IsRoot() bool {
	return os.Geteuid() == 0
}

// RunCommand executes a shell command and returns output
func RunCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// ServiceExists checks if a systemd service exists
func ServiceExists(serviceName string) bool {
	cmd := exec.Command("systemctl", "list-unit-files", serviceName)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), serviceName)
}

// IsServiceRunning checks if a systemd service is running
func IsServiceRunning(serviceName string) bool {
	cmd := exec.Command("systemctl", "is-active", serviceName)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) == "active"
}

