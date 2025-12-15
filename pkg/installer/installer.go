package installer

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/magetaba/mtpp/internal/constants"
	"github.com/magetaba/mtpp/internal/utils"
	"github.com/magetaba/mtpp/pkg/config"
)

type Installer struct {
	Config *config.ProxyConfig
	OSInfo *utils.OSInfo
}

func NewInstaller() (*Installer, error) {
	osInfo, err := utils.DetectOS()
	if err != nil {
		return nil, fmt.Errorf("failed to detect OS: %w", err)
	}

	return &Installer{
		Config: config.NewDefaultConfig(),
		OSInfo: osInfo,
	}, nil
}

// CheckPrerequisites checks if all prerequisites are met
func (i *Installer) CheckPrerequisites() error {
	if !utils.IsRoot() {
		return fmt.Errorf("this installer must be run as root")
	}

	// Check if service already exists
	if utils.ServiceExists(constants.DefaultSystemdUnit) {
		return fmt.Errorf("MTProxy service is already installed")
	}

	return nil
}

// InstallDependencies installs required system dependencies
func (i *Installer) InstallDependencies() error {
	fmt.Println("Installing dependencies...")

	var cmd *exec.Cmd

	switch i.OSInfo.PkgManager {
	case constants.PackageManagerAPT:
		// Update package lists
		if _, err := utils.RunCommand("apt-get", "update"); err != nil {
			return fmt.Errorf("failed to update package lists: %w", err)
		}
		// Install dependencies
		cmd = exec.Command("apt-get", "install", "-y",
			"git", "curl", "build-essential", "libssl-dev", "zlib1g-dev")

	case constants.PackageManagerYUM:
		cmd = exec.Command("yum", "install", "-y",
			"git", "curl", "openssl-devel", "zlib-devel")
		if _, err := utils.RunCommand("yum", "groupinstall", "-y", "Development Tools"); err != nil {
			return fmt.Errorf("failed to install development tools: %w", err)
		}

	case constants.PackageManagerDNF:
		cmd = exec.Command("dnf", "install", "-y",
			"git", "curl", "openssl-devel", "zlib-devel")
		if _, err := utils.RunCommand("dnf", "groupinstall", "-y", "Development Tools"); err != nil {
			return fmt.Errorf("failed to install development tools: %w", err)
		}

	default:
		return fmt.Errorf("unsupported package manager: %s", i.OSInfo.PkgManager)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to install dependencies: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Dependencies installed successfully")
	return nil
}

// CreateSystemUser creates a dedicated system user for the proxy
func (i *Installer) CreateSystemUser() error {
	fmt.Println("Creating system user...")

	// Check if user already exists
	if _, err := exec.Command("id", constants.ServiceUser).Output(); err == nil {
		fmt.Println("User already exists, skipping...")
		return nil
	}

	cmd := exec.Command("useradd", "--system", "--no-create-home",
		"--shell", "/bin/false", constants.ServiceUser)
	
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create user: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("System user created successfully")
	return nil
}

// SetupDirectories creates required directories
func (i *Installer) SetupDirectories() error {
	fmt.Println("Setting up directories...")

	dirs := []string{
		i.Config.InstallDir,
		i.Config.ConfigDir,
		i.Config.LogDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}

		// Set ownership
		cmd := exec.Command("chown", "-R",
			fmt.Sprintf("%s:%s", constants.ServiceUser, constants.ServiceGroup), dir)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to set ownership for %s: %w\nOutput: %s",
				dir, err, string(output))
		}
	}

	fmt.Println("Directories created successfully")
	return nil
}

// CloneMTProxy clones the MTProxy repository
func (i *Installer) CloneMTProxy() error {
	fmt.Println("Cloning MTProxy repository...")

	repoDir := filepath.Join(i.Config.InstallDir, "MTProxy")

	// Check if already cloned
	if _, err := os.Stat(repoDir); err == nil {
		fmt.Println("Repository already exists, pulling latest changes...")
		cmd := exec.Command("git", "-C", repoDir, "pull")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to pull repository: %w\nOutput: %s", err, string(output))
		}
		return nil
	}

	cmd := exec.Command("git", "clone", constants.MTProxyRepoURL, repoDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to clone repository: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Repository cloned successfully")
	return nil
}

// BuildMTProxy builds the MTProxy binary
func (i *Installer) BuildMTProxy() error {
	fmt.Println("Building MTProxy...")

	repoDir := filepath.Join(i.Config.InstallDir, "MTProxy")

	// Run make
	cmd := exec.Command("make")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to build MTProxy: %w\nOutput: %s", err, string(output))
	}

	// Copy binary to install directory
	srcBinary := filepath.Join(repoDir, "objs/bin/mtproto-proxy")
	dstBinary := filepath.Join(i.Config.InstallDir, "mtproto-proxy")

	input, err := os.ReadFile(srcBinary)
	if err != nil {
		return fmt.Errorf("failed to read built binary: %w", err)
	}

	if err := os.WriteFile(dstBinary, input, 0755); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	fmt.Println("MTProxy built successfully")
	return nil
}

// DownloadTelegramConfigs downloads required configuration files from Telegram
func (i *Installer) DownloadTelegramConfigs() error {
	fmt.Println("Downloading Telegram configuration files...")

	configs := map[string]string{
		constants.TelegramSecretURL: filepath.Join(i.Config.ConfigDir, constants.DefaultSecretFile),
		constants.TelegramConfigURL: filepath.Join(i.Config.ConfigDir, constants.DefaultConfigFile),
	}

	for url, destPath := range configs {
		if err := downloadFile(url, destPath); err != nil {
			return fmt.Errorf("failed to download %s: %w", url, err)
		}
		fmt.Printf("Downloaded: %s\n", filepath.Base(destPath))
	}

	fmt.Println("Configuration files downloaded successfully")
	return nil
}

// GenerateSecrets generates proxy secrets
func (i *Installer) GenerateSecrets(count int, useFakeTLS bool) error {
	fmt.Println("Generating secrets...")

	for idx := 0; idx < count; idx++ {
		var secret string
		var err error

		if useFakeTLS {
			secret, err = utils.GenerateFakeTLSSecret(16)
		} else {
			secret, err = utils.GenerateSecret(16)
		}

		if err != nil {
			return fmt.Errorf("failed to generate secret: %w", err)
		}

		i.Config.Secrets = append(i.Config.Secrets, secret)
		fmt.Printf("Generated secret %d: %s\n", idx+1, secret)
	}

	i.Config.FakeTLSEnabled = useFakeTLS

	return nil
}

// SaveConfiguration saves the proxy configuration
func (i *Installer) SaveConfiguration() error {
	fmt.Println("Saving configuration...")

	configPath := filepath.Join(i.Config.ConfigDir, "config.yaml")
	if err := i.Config.Save(configPath); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Println("Configuration saved successfully")
	return nil
}

// Install performs the complete installation
func (i *Installer) Install() error {
	steps := []struct {
		name string
		fn   func() error
	}{
		{"Checking prerequisites", i.CheckPrerequisites},
		{"Installing dependencies", i.InstallDependencies},
		{"Creating system user", i.CreateSystemUser},
		{"Setting up directories", i.SetupDirectories},
		{"Cloning MTProxy", i.CloneMTProxy},
		{"Building MTProxy", i.BuildMTProxy},
		{"Downloading Telegram configs", i.DownloadTelegramConfigs},
		{"Saving configuration", i.SaveConfiguration},
	}

	for idx, step := range steps {
		fmt.Printf("\n[%d/%d] %s...\n", idx+1, len(steps), step.name)
		if err := step.fn(); err != nil {
			return fmt.Errorf("installation failed at step '%s': %w", step.name, err)
		}
	}

	fmt.Println("\n✓ Installation completed successfully!")
	return nil
}

// downloadFile downloads a file from a URL
func downloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// PrintConnectionInfo prints connection information for users
func (i *Installer) PrintConnectionInfo() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("MTProto Proxy Connection Information")
	fmt.Println(strings.Repeat("=", 60))
	
	// Get public IP (simplified - in real scenario would detect actual IP)
	fmt.Println("\nYour proxy secrets:")
	for idx, secret := range i.Config.Secrets {
		fmt.Printf("  %d. %s\n", idx+1, secret)
		// Generate connection link
		// Format: tg://proxy?server=SERVER&port=PORT&secret=SECRET
		fmt.Printf("     Link: tg://proxy?server=YOUR_SERVER_IP&port=%d&secret=%s\n",
			i.Config.Port, secret)
	}

	fmt.Println("\nNext steps:")
	fmt.Println("  1. Start the service: mtpp start")
	fmt.Println("  2. Check status: mtpp status")
	fmt.Println("  3. Register with @MTProxybot on Telegram")
	fmt.Println(strings.Repeat("=", 60))
}

