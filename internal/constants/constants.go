package constants

const (
	// Version information
	Version = "1.0.0"
	AppName = "MTProto Proxy"

	// Default paths
	DefaultInstallDir    = "/opt/mtproxy"
	DefaultConfigDir     = "/etc/mtproxy"
	DefaultLogDir        = "/var/log/mtproxy"
	DefaultSecretFile    = "proxy-secret"
	DefaultConfigFile    = "proxy-multi.conf"
	DefaultSystemdUnit   = "mtproxy.service"

	// Telegram endpoints
	TelegramSecretURL = "https://core.telegram.org/getProxySecret"
	TelegramConfigURL = "https://core.telegram.org/getProxyConfig"

	// MTProxy repository
	MTProxyRepoURL = "https://github.com/TelegramMessenger/MTProxy"

	// Default ports
	DefaultProxyPort = 443
	DefaultStatsPort = 8888

	// Service configuration
	ServiceUser  = "mtproxy"
	ServiceGroup = "mtproxy"

	// FakeTLS configurations
	FakeTLSSecretPrefix = "dd"
	FakeTLSSecretLength = 32

	// Obfuscation modes
	ObfuscationNone       = "none"
	ObfuscationBasic      = "basic"
	ObfuscationAggressive = "aggressive"
	ObfuscationCustom     = "custom"
)

// Supported OS types
const (
	OSUbuntu   = "ubuntu"
	OSDebian   = "debian"
	OSCentOS   = "centos"
	OSAlmaLinux = "almalinux"
	OSRockyLinux = "rocky"
	OSRHEL     = "rhel"
)

// Package managers
const (
	PackageManagerAPT = "apt"
	PackageManagerYUM = "yum"
	PackageManagerDNF = "dnf"
)

