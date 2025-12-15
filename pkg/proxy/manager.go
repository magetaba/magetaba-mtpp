package proxy

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/magetaba/mtpp/pkg/config"
	"github.com/magetaba/mtpp/pkg/installer"
	"github.com/magetaba/mtpp/pkg/system"
)

// Manager handles proxy lifecycle operations
type Manager struct {
	Config  *config.ProxyConfig
	Service *system.ServiceManager
}

// NewManager creates a new proxy manager
func NewManager() (*Manager, error) {
	// Try to load existing config
	configPath := config.GetConfigPath()
	var cfg *config.ProxyConfig
	var err error

	if _, err := os.Stat(configPath); err == nil {
		cfg, err = config.LoadConfig(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load config: %w", err)
		}
	} else {
		cfg = config.NewDefaultConfig()
	}

	return &Manager{
		Config:  cfg,
		Service: system.NewServiceManager(cfg),
	}, nil
}

// Install performs installation
func (m *Manager) Install() error {
	inst, err := installer.NewInstaller()
	if err != nil {
		return fmt.Errorf("failed to create installer: %w", err)
	}

	// Copy configuration if provided
	if m.Config != nil {
		inst.Config = m.Config
	}

	// Run installation
	if err := inst.Install(); err != nil {
		return err
	}

	// Create systemd service
	m.Service = system.NewServiceManager(inst.Config)
	if err := m.Service.CreateSystemdUnit(); err != nil {
		return fmt.Errorf("failed to create systemd service: %w", err)
	}

	// Enable service
	if err := m.Service.Enable(); err != nil {
		return fmt.Errorf("failed to enable service: %w", err)
	}

	// Print connection info
	inst.PrintConnectionInfo()

	return nil
}

// Uninstall removes the proxy
func (m *Manager) Uninstall() error {
	fmt.Println("Uninstalling MTProxy...")

	// Remove service
	if m.Service.IsInstalled() {
		if err := m.Service.Remove(); err != nil {
			fmt.Printf("Warning: failed to remove service: %v\n", err)
		}
	}

	// Remove directories
	dirs := []string{
		m.Config.InstallDir,
		m.Config.ConfigDir,
		m.Config.LogDir,
	}

	for _, dir := range dirs {
		fmt.Printf("Removing %s...\n", dir)
		if err := os.RemoveAll(dir); err != nil {
			fmt.Printf("Warning: failed to remove %s: %v\n", dir, err)
		}
	}

	fmt.Println("✓ Uninstallation completed")
	return nil
}

// Update updates the proxy
func (m *Manager) Update() error {
	fmt.Println("Updating MTProxy...")

	inst, err := installer.NewInstaller()
	if err != nil {
		return fmt.Errorf("failed to create installer: %w", err)
	}

	inst.Config = m.Config

	// Stop service
	if m.Service.IsRunning() {
		if err := m.Service.Stop(); err != nil {
			return fmt.Errorf("failed to stop service: %w", err)
		}
	}

	// Update MTProxy
	if err := inst.CloneMTProxy(); err != nil {
		return err
	}

	if err := inst.BuildMTProxy(); err != nil {
		return err
	}

	if err := inst.DownloadTelegramConfigs(); err != nil {
		return err
	}

	// Restart service
	if err := m.Service.Start(); err != nil {
		return fmt.Errorf("failed to start service: %w", err)
	}

	fmt.Println("✓ Update completed successfully")
	return nil
}

// GetStats retrieves proxy statistics
func (m *Manager) GetStats() (string, error) {
	// This would connect to the stats port and retrieve statistics
	// For now, we'll return basic service status
	return m.Service.Status()
}

// IsInstalled checks if the proxy is installed
func (m *Manager) IsInstalled() bool {
	// Check if installation directory exists and service is configured
	if _, err := os.Stat(m.Config.InstallDir); os.IsNotExist(err) {
		return false
	}

	binaryPath := filepath.Join(m.Config.InstallDir, "mtproto-proxy")
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		return false
	}

	return m.Service.IsInstalled()
}

