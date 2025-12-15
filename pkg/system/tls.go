package system

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// TLSManager handles TLS certificate management
type TLSManager struct {
	Domain      string
	CertPath    string
	KeyPath     string
	Email       string
	ConfigDir   string
}

// NewTLSManager creates a new TLS manager
func NewTLSManager(domain, configDir string) *TLSManager {
	return &TLSManager{
		Domain:    domain,
		ConfigDir: configDir,
		CertPath:  filepath.Join(configDir, "cert.pem"),
		KeyPath:   filepath.Join(configDir, "key.pem"),
	}
}

// InstallCertbot installs certbot for Let's Encrypt certificates
func (t *TLSManager) InstallCertbot() error {
	fmt.Println("Installing certbot...")

	// Detect package manager and install certbot
	if commandExists("apt-get") {
		cmd := exec.Command("apt-get", "install", "-y", "certbot")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install certbot: %w\nOutput: %s", err, string(output))
		}
	} else if commandExists("yum") {
		cmd := exec.Command("yum", "install", "-y", "certbot")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install certbot: %w\nOutput: %s", err, string(output))
		}
	} else if commandExists("dnf") {
		cmd := exec.Command("dnf", "install", "-y", "certbot")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to install certbot: %w\nOutput: %s", err, string(output))
		}
	} else {
		return fmt.Errorf("unsupported package manager")
	}

	fmt.Println("Certbot installed successfully")
	return nil
}

// ObtainCertificate obtains a Let's Encrypt certificate
func (t *TLSManager) ObtainCertificate(email string) error {
	if t.Domain == "" {
		return fmt.Errorf("domain is required")
	}

	fmt.Printf("Obtaining Let's Encrypt certificate for %s...\n", t.Domain)

	// Check if certbot is installed
	if !commandExists("certbot") {
		if err := t.InstallCertbot(); err != nil {
			return err
		}
	}

	// Run certbot in standalone mode
	cmd := exec.Command("certbot", "certonly", "--standalone",
		"--non-interactive",
		"--agree-tos",
		"--email", email,
		"-d", t.Domain)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to obtain certificate: %w\nOutput: %s", err, string(output))
	}

	// Copy certificates to config directory
	letsencryptCertPath := fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", t.Domain)
	letsencryptKeyPath := fmt.Sprintf("/etc/letsencrypt/live/%s/privkey.pem", t.Domain)

	if err := copyFile(letsencryptCertPath, t.CertPath); err != nil {
		return fmt.Errorf("failed to copy certificate: %w", err)
	}

	if err := copyFile(letsencryptKeyPath, t.KeyPath); err != nil {
		return fmt.Errorf("failed to copy key: %w", err)
	}

	fmt.Println("Certificate obtained successfully")
	return nil
}

// RenewCertificate renews the Let's Encrypt certificate
func (t *TLSManager) RenewCertificate() error {
	fmt.Println("Renewing certificate...")

	cmd := exec.Command("certbot", "renew", "--non-interactive")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to renew certificate: %w\nOutput: %s", err, string(output))
	}

	// Copy renewed certificates
	letsencryptCertPath := fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", t.Domain)
	letsencryptKeyPath := fmt.Sprintf("/etc/letsencrypt/live/%s/privkey.pem", t.Domain)

	if err := copyFile(letsencryptCertPath, t.CertPath); err != nil {
		return fmt.Errorf("failed to copy certificate: %w", err)
	}

	if err := copyFile(letsencryptKeyPath, t.KeyPath); err != nil {
		return fmt.Errorf("failed to copy key: %w", err)
	}

	fmt.Println("Certificate renewed successfully")
	return nil
}

// InstallCustomCertificate installs a custom TLS certificate
func (t *TLSManager) InstallCustomCertificate(certPath, keyPath string) error {
	fmt.Println("Installing custom certificate...")

	// Validate files exist
	if _, err := os.Stat(certPath); os.IsNotExist(err) {
		return fmt.Errorf("certificate file not found: %s", certPath)
	}

	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		return fmt.Errorf("key file not found: %s", keyPath)
	}

	// Copy to config directory
	if err := copyFile(certPath, t.CertPath); err != nil {
		return fmt.Errorf("failed to copy certificate: %w", err)
	}

	if err := copyFile(keyPath, t.KeyPath); err != nil {
		return fmt.Errorf("failed to copy key: %w", err)
	}

	// Set appropriate permissions
	os.Chmod(t.CertPath, 0644)
	os.Chmod(t.KeyPath, 0600)

	fmt.Println("Custom certificate installed successfully")
	return nil
}

// ValidateCertificate validates the installed certificate
func (t *TLSManager) ValidateCertificate() error {
	if _, err := os.Stat(t.CertPath); os.IsNotExist(err) {
		return fmt.Errorf("certificate not found: %s", t.CertPath)
	}

	if _, err := os.Stat(t.KeyPath); os.IsNotExist(err) {
		return fmt.Errorf("key not found: %s", t.KeyPath)
	}

	// Use openssl to validate certificate
	cmd := exec.Command("openssl", "x509", "-in", t.CertPath, "-text", "-noout")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("invalid certificate: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// GetCertificateInfo returns information about the certificate
func (t *TLSManager) GetCertificateInfo() (string, error) {
	cmd := exec.Command("openssl", "x509", "-in", t.CertPath, "-text", "-noout")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get certificate info: %w", err)
	}

	return string(output), nil
}

// SetupAutoRenewal sets up automatic certificate renewal
func (t *TLSManager) SetupAutoRenewal() error {
	fmt.Println("Setting up automatic certificate renewal...")

	// Create a cron job for renewal
	cronJob := fmt.Sprintf("0 0 * * * certbot renew --quiet --post-hook 'systemctl restart mtproxy'\n")
	
	// Check if cron job already exists
	cmd := exec.Command("crontab", "-l")
	output, _ := cmd.Output()
	
	if strings.Contains(string(output), "certbot renew") {
		fmt.Println("Auto-renewal already configured")
		return nil
	}

	// Add cron job
	cmd = exec.Command("bash", "-c", fmt.Sprintf("(crontab -l 2>/dev/null; echo '%s') | crontab -", cronJob))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to setup auto-renewal: %w", err)
	}

	fmt.Println("Auto-renewal configured successfully")
	return nil
}

// commandExists checks if a command exists
func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, input, 0644)
}

