package system

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/magetaba/mtpp/internal/constants"
	"github.com/magetaba/mtpp/internal/utils"
	"github.com/magetaba/mtpp/pkg/config"
)

const systemdUnitTemplate = `[Unit]
Description=MTProto Proxy
After=network.target

[Service]
Type=simple
User={{.User}}
Group={{.Group}}
WorkingDirectory={{.WorkingDir}}
ExecStart={{.ExecStart}}
Restart=on-failure
RestartSec=5s
StandardOutput=append:{{.LogFile}}
StandardError=append:{{.LogFile}}

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths={{.ConfigDir}} {{.LogDir}}

[Install]
WantedBy=multi-user.target
`

type ServiceManager struct {
	Config *config.ProxyConfig
}

func NewServiceManager(cfg *config.ProxyConfig) *ServiceManager {
	return &ServiceManager{Config: cfg}
}

// CreateSystemdUnit creates the systemd service unit file
func (s *ServiceManager) CreateSystemdUnit() error {
	fmt.Println("Creating systemd service unit...")

	// Prepare template data
	data := map[string]string{
		"User":       constants.ServiceUser,
		"Group":      constants.ServiceGroup,
		"WorkingDir": s.Config.InstallDir,
		"ExecStart":  s.buildExecStartCommand(),
		"ConfigDir":  s.Config.ConfigDir,
		"LogDir":     s.Config.LogDir,
		"LogFile":    filepath.Join(s.Config.LogDir, "mtproxy.log"),
	}

	// Parse and execute template
	tmpl, err := template.New("systemd").Parse(systemdUnitTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	unitPath := filepath.Join("/etc/systemd/system", constants.DefaultSystemdUnit)
	file, err := os.Create(unitPath)
	if err != nil {
		return fmt.Errorf("failed to create unit file: %w", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to write unit file: %w", err)
	}

	// Reload systemd
	if _, err := utils.RunCommand("systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	fmt.Println("Systemd service unit created successfully")
	return nil
}

// buildExecStartCommand builds the mtproto-proxy command line
func (s *ServiceManager) buildExecStartCommand() string {
	binaryPath := filepath.Join(s.Config.InstallDir, "mtproto-proxy")
	secretPath := filepath.Join(s.Config.ConfigDir, constants.DefaultSecretFile)
	configPath := filepath.Join(s.Config.ConfigDir, constants.DefaultConfigFile)

	cmd := []string{
		binaryPath,
		"-u", constants.ServiceUser,
		"-p", fmt.Sprintf("%d", s.Config.StatsPort),
		"-H", fmt.Sprintf("%d", s.Config.Port),
	}

	// Add secrets
	for _, secret := range s.Config.Secrets {
		cmd = append(cmd, "-S", secret)
	}

	// Add proxy tag if configured
	if s.Config.ProxyTag != "" {
		cmd = append(cmd, "-P", s.Config.ProxyTag)
	}

	// Add configuration files
	cmd = append(cmd, "--aes-pwd", secretPath, configPath)

	// Add workers
	cmd = append(cmd, "-M", fmt.Sprintf("%d", s.Config.Workers))

	return strings.Join(cmd, " ")
}

// Start starts the proxy service
func (s *ServiceManager) Start() error {
	fmt.Println("Starting MTProxy service...")
	
	cmd := exec.Command("systemctl", "start", constants.DefaultSystemdUnit)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start service: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Service started successfully")
	return nil
}

// Stop stops the proxy service
func (s *ServiceManager) Stop() error {
	fmt.Println("Stopping MTProxy service...")
	
	cmd := exec.Command("systemctl", "stop", constants.DefaultSystemdUnit)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to stop service: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Service stopped successfully")
	return nil
}

// Restart restarts the proxy service
func (s *ServiceManager) Restart() error {
	fmt.Println("Restarting MTProxy service...")
	
	cmd := exec.Command("systemctl", "restart", constants.DefaultSystemdUnit)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to restart service: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Service restarted successfully")
	return nil
}

// Status gets the service status
func (s *ServiceManager) Status() (string, error) {
	cmd := exec.Command("systemctl", "status", constants.DefaultSystemdUnit)
	output, _ := cmd.CombinedOutput() // Don't check error as it returns non-zero for inactive services
	return string(output), nil
}

// Enable enables the service to start on boot
func (s *ServiceManager) Enable() error {
	fmt.Println("Enabling MTProxy service...")
	
	cmd := exec.Command("systemctl", "enable", constants.DefaultSystemdUnit)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to enable service: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Service enabled successfully")
	return nil
}

// Disable disables the service from starting on boot
func (s *ServiceManager) Disable() error {
	fmt.Println("Disabling MTProxy service...")
	
	cmd := exec.Command("systemctl", "disable", constants.DefaultSystemdUnit)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to disable service: %w\nOutput: %s", err, string(output))
	}

	fmt.Println("Service disabled successfully")
	return nil
}

// IsInstalled checks if the service is installed
func (s *ServiceManager) IsInstalled() bool {
	return utils.ServiceExists(constants.DefaultSystemdUnit)
}

// IsRunning checks if the service is running
func (s *ServiceManager) IsRunning() bool {
	return utils.IsServiceRunning(constants.DefaultSystemdUnit)
}

// GetLogs retrieves the service logs
func (s *ServiceManager) GetLogs(lines int) (string, error) {
	cmd := exec.Command("journalctl", "-u", constants.DefaultSystemdUnit,
		"-n", fmt.Sprintf("%d", lines), "--no-pager")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get logs: %w", err)
	}
	return string(output), nil
}

// Remove removes the systemd service unit
func (s *ServiceManager) Remove() error {
	fmt.Println("Removing systemd service...")

	// Stop and disable service first
	s.Stop()
	s.Disable()

	// Remove unit file
	unitPath := filepath.Join("/etc/systemd/system", constants.DefaultSystemdUnit)
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove unit file: %w", err)
	}

	// Reload systemd
	if _, err := utils.RunCommand("systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("failed to reload systemd: %w", err)
	}

	fmt.Println("Systemd service removed successfully")
	return nil
}

