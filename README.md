# MTProto Proxy Enhanced (MTPP)

A comprehensive, production-ready fork of the [Official MTProto Telegram Proxy](https://github.com/TelegramMessenger/MTProxy) with enhanced obfuscation, FakeTLS support, and a user-friendly Go-based installer.

## Features

- 🚀 **Easy Installation**: Single-binary installer with interactive menu
- 🔐 **Enhanced Security**: FakeTLS obfuscation and encryption hardening
- 🌍 **Multi-OS Support**: Ubuntu, Debian, CentOS, AlmaLinux, Rocky Linux, RHEL
- 🎭 **Traffic Obfuscation**: Multiple obfuscation modes to evade DPI
- 🔧 **Service Management**: Full systemd integration with lifecycle management
- 📊 **Configuration Validation**: Built-in validation for all settings
- 🔄 **Easy Updates**: One-command proxy updates
- 🎯 **Domain Fronting**: Optional domain-based camouflage

## Architecture

This project follows a modular architecture with clear separation of concerns:

- **Installer Layer**: Go-based CLI with menu-driven interface
- **Configuration Engine**: YAML-based configuration with validation
- **Proxy Core**: Enhanced MTProxy with obfuscation support
- **System Integration**: Systemd service management and monitoring

See [Architecture.md](Architecture.md) for detailed architecture documentation.

## Quick Start

### Prerequisites

- Linux OS (Ubuntu, Debian, CentOS, RHEL-based)
- Root access (sudo)
- Internet connection

### Installation

1. **Build the installer**:

```bash
git clone https://github.com/magetaba/mtpp.git
cd mtpp
make build
sudo make install
```

2. **Run the installer**:

```bash
sudo mtpp
```

3. **Follow the interactive menu** to:
   - Install MTProxy
   - Configure obfuscation and FakeTLS
   - Set up domain fronting (optional)
   - Start the service

### Command Line Usage

```bash
# Show main menu
sudo mtpp

# Direct commands
sudo mtpp install      # Install proxy
sudo mtpp start        # Start service
sudo mtpp stop         # Stop service
sudo mtpp restart      # Restart service
sudo mtpp status       # Show status
sudo mtpp update       # Update proxy
sudo mtpp uninstall    # Uninstall proxy
sudo mtpp config       # Manage configuration
```

## Configuration

Configuration is stored in `/etc/mtproxy/config.yaml`. Example:

```yaml
port: 443
stats_port: 8888
secrets:
  - "dd0123456789abcdef0123456789abcdef"
workers: 2
obfuscation_enabled: true
obfuscation_mode: "aggressive"
faketls_enabled: true
domain_fronting_enabled: false
user: "mtproxy"
group: "mtproxy"
install_dir: "/opt/mtproxy"
config_dir: "/etc/mtproxy"
log_dir: "/var/log/mtproxy"
```

## FakeTLS Support

FakeTLS makes your proxy traffic look like standard HTTPS connections:

- **Basic Mode**: Minimal obfuscation (0-64 bytes padding)
- **Aggressive Mode**: Strong obfuscation (32-256 bytes padding + timing jitter)
- **Stealth Mode**: Maximum obfuscation (64-512 bytes padding + timing jitter)

To enable FakeTLS, your secret must start with `dd`:

```
dd0123456789abcdef0123456789abcdef
```

## Service Management

The proxy runs as a systemd service:

```bash
# Check status
systemctl status mtproxy

# View logs
journalctl -u mtproxy -f

# Enable auto-start on boot
systemctl enable mtproxy
```

## Connecting Clients

After installation, share connection links with users:

```
tg://proxy?server=YOUR_SERVER_IP&port=443&secret=dd0123456789abcdef0123456789abcdef
```

Or use QR codes for mobile clients.

## Register with Telegram

1. Contact [@MTProxybot](https://t.me/MTProxybot) on Telegram
2. Register your proxy to get a proxy tag
3. Add the tag via the menu: **Setting Sponsored Channel**

This enables statistics and optional sponsored channels.

## Security Considerations

- Run with minimal privileges (dedicated `mtproxy` user)
- Secrets are stored securely in `/etc/mtproxy/`
- Service runs with systemd security hardening
- Logs contain no sensitive information
- Regular updates recommended

## Troubleshooting

### Installation fails with "permission denied"
Run with sudo: `sudo mtpp`

### Service won't start
Check logs: `journalctl -u mtproxy -xe`

### Port already in use
Change the port in config and recreate the service

### Connection issues
- Verify firewall rules allow the proxy port
- Check that Telegram configs are up-to-date: `sudo mtpp update`
- Ensure correct secret format (32 hex chars, optionally prefixed with `dd`)

## Development

### Building from Source

```bash
# Install dependencies
make deps

# Build
make build

# Run tests
make test

# Format code
make format

# Run linter
make lint
```

### Project Structure

```
.
├── cmd/mtpp/           # Main application entry point
├── pkg/
│   ├── installer/      # Installation logic
│   ├── config/         # Configuration management
│   ├── menu/           # Interactive menu system
│   ├── proxy/          # Proxy lifecycle management
│   ├── system/         # System integration (systemd)
│   └── obfuscation/    # FakeTLS and obfuscation
├── internal/
│   ├── constants/      # Application constants
│   └── utils/          # Utility functions
├── Architecture.md     # Architecture documentation
├── USECASE.md         # Use cases and requirements
└── RULES.md           # Development guidelines
```

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

See [RULES.md](RULES.md) for development guidelines.

## License

This project inherits the license from the original MTProxy:
- GPLv2 (see [GPLv2](https://github.com/TelegramMessenger/MTProxy/blob/master/GPLv2))
- LGPLv2 (see [LGPLv2](https://github.com/TelegramMessenger/MTProxy/blob/master/LGPLv2))

## Acknowledgments

- [Telegram Messenger](https://telegram.org/) for the original MTProxy
- All contributors to the MTProxy project

## Links

- [Official MTProxy Repository](https://github.com/TelegramMessenger/MTProxy)
- [Telegram MTProxy Bot](https://t.me/MTProxybot)
- [Telegram Documentation](https://core.telegram.org/)

---

**Note**: This proxy is for personal and community use. Ensure compliance with local laws and Telegram's Terms of Service.
