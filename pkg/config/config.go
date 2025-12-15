package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ProxyConfig represents the proxy configuration
type ProxyConfig struct {
	// Basic settings
	Port       int      `yaml:"port"`
	StatsPort  int      `yaml:"stats_port"`
	Secrets    []string `yaml:"secrets"`
	Workers    int      `yaml:"workers"`

	// Obfuscation settings
	ObfuscationEnabled bool   `yaml:"obfuscation_enabled"`
	ObfuscationMode    string `yaml:"obfuscation_mode"`
	FakeTLSEnabled     bool   `yaml:"faketls_enabled"`

	// Domain fronting
	DomainFrontingEnabled bool   `yaml:"domain_fronting_enabled"`
	Domain                string `yaml:"domain,omitempty"`
	TLSCertPath           string `yaml:"tls_cert_path,omitempty"`
	TLSKeyPath            string `yaml:"tls_key_path,omitempty"`

	// Sponsored channel
	SponsoredChannel string `yaml:"sponsored_channel,omitempty"`
	ProxyTag         string `yaml:"proxy_tag,omitempty"`

	// System settings
	User         string `yaml:"user"`
	Group        string `yaml:"group"`
	InstallDir   string `yaml:"install_dir"`
	ConfigDir    string `yaml:"config_dir"`
	LogDir       string `yaml:"log_dir"`

	// Advanced settings
	AdvancedOptions map[string]interface{} `yaml:"advanced_options,omitempty"`
}

// NewDefaultConfig creates a new configuration with default values
func NewDefaultConfig() *ProxyConfig {
	return &ProxyConfig{
		Port:                   443,
		StatsPort:              8888,
		Secrets:                []string{},
		Workers:                1,
		ObfuscationEnabled:     false,
		ObfuscationMode:        "none",
		FakeTLSEnabled:         false,
		DomainFrontingEnabled:  false,
		User:                   "mtproxy",
		Group:                  "mtproxy",
		InstallDir:             "/opt/mtproxy",
		ConfigDir:              "/etc/mtproxy",
		LogDir:                 "/var/log/mtproxy",
		AdvancedOptions:        make(map[string]interface{}),
	}
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*ProxyConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := NewDefaultConfig()
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return config, nil
}

// Save saves the configuration to a YAML file
func (c *ProxyConfig) Save(path string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate validates the configuration
func (c *ProxyConfig) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port number: %d", c.Port)
	}

	if c.StatsPort < 1 || c.StatsPort > 65535 {
		return fmt.Errorf("invalid stats port number: %d", c.StatsPort)
	}

	if len(c.Secrets) == 0 {
		return fmt.Errorf("at least one secret is required")
	}

	if c.Workers < 1 {
		return fmt.Errorf("workers must be at least 1")
	}

	if c.DomainFrontingEnabled && c.Domain == "" {
		return fmt.Errorf("domain is required when domain fronting is enabled")
	}

	return nil
}

// GetConfigPath returns the path to the main config file
func GetConfigPath() string {
	return filepath.Join("/etc/mtproxy", "config.yaml")
}

