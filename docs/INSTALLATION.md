## Installation Guide

Detailed installation instructions for MTProto Proxy Enhanced.

### System Requirements

- **Operating System**: Linux (Ubuntu 20.04+, Debian 10+, CentOS 7+, AlmaLinux 8+, Rocky Linux 8+)
- **Architecture**: x86_64 (amd64) or ARM64
- **RAM**: Minimum 512MB, recommended 1GB+
- **Disk Space**: 500MB free space
- **Network**: Public IP address and open firewall ports
- **Privileges**: Root access (sudo)

### Quick Installation

```bash
# Download and run the bootstrap installer
curl -fsSL https://raw.githubusercontent.com/magetaba/mtpp/main/install.sh -o install.sh
sudo bash install.sh

# Run the interactive installer
sudo mtpp
```

### Manual Installation

#### 1. Install Go (if not already installed)

```bash
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
```

#### 2. Clone and Build

```bash
git clone https://github.com/magetaba/mtpp.git
cd mtpp
make deps
make build
sudo make install
```

#### 3. Run Installer

```bash
sudo mtpp
```

### Configuration Options

During installation, you'll be prompted for:

1. **Proxy Port** (default: 443)
   - Port for client connections
   - Recommended: 443 (HTTPS) or 8443

2. **Number of Workers** (default: 1)
   - CPU cores to use
   - Recommended: Number of CPU cores

3. **FakeTLS Obfuscation** (yes/no)
   - Enables traffic obfuscation
   - Recommended: Yes for censored regions

4. **Secret Generation**
   - Automatically generated
   - Prefix with `dd` if FakeTLS enabled

### Post-Installation

#### Start the Service

```bash
sudo mtpp start
```

#### Check Status

```bash
sudo mtpp status
# or
sudo systemctl status mtproxy
```

#### View Logs

```bash
sudo journalctl -u mtproxy -f
```

#### Enable Auto-Start

```bash
sudo systemctl enable mtproxy
```

### Firewall Configuration

#### UFW (Ubuntu/Debian)

```bash
sudo ufw allow 443/tcp
sudo ufw allow 8888/tcp  # Stats port (localhost only)
sudo ufw reload
```

#### Firewalld (CentOS/RHEL)

```bash
sudo firewall-cmd --permanent --add-port=443/tcp
sudo firewall-cmd --reload
```

#### iptables

```bash
sudo iptables -A INPUT -p tcp --dport 443 -j ACCEPT
sudo iptables-save | sudo tee /etc/iptables/rules.v4
```

### Verifying Installation

1. **Check service status**:

```bash
sudo systemctl status mtproxy
```

2. **Test connectivity**:

```bash
curl -I http://localhost:8888/stats
```

3. **Check logs for errors**:

```bash
sudo journalctl -u mtproxy --no-pager | tail -50
```

### Getting Connection Links

After installation, connection information is displayed:

```
tg://proxy?server=YOUR_SERVER_IP&port=443&secret=dd0123456789abcdef
```

Share this link with users or generate QR codes.

### Registering with Telegram

1. Open Telegram and contact [@MTProxybot](https://t.me/MTProxybot)
2. Send your proxy connection link
3. Receive a proxy tag
4. Add the tag:

```bash
sudo mtpp
# Select "Setting Sponsored Channel"
# Enter the proxy tag
```

5. Restart the service:

```bash
sudo mtpp restart
```

### Troubleshooting

#### Installation Fails

**Error**: "Go command not found"
```bash
# Manually install Go (see step 1 above)
export PATH=$PATH:/usr/local/go/bin
```

**Error**: "Permission denied"
```bash
# Run with sudo
sudo mtpp
```

**Error**: "Port already in use"
```bash
# Check what's using the port
sudo lsof -i :443
# Kill the process or choose a different port
```

#### Service Won't Start

**Check logs**:
```bash
sudo journalctl -u mtproxy -xe
```

**Common issues**:
- Port already in use
- Insufficient permissions
- Missing configuration files
- Invalid secrets

**Solutions**:
```bash
# Recreate configuration
sudo mtpp config

# Reinstall
sudo mtpp uninstall
sudo mtpp install
```

#### Connection Issues

**Can't connect from clients**:
1. Verify firewall allows the port
2. Check server has public IP
3. Verify secret is correct
4. Check service is running

**Slow connections**:
1. Increase workers in config
2. Check server resources
3. Update Telegram configs: `sudo mtpp update`

### Advanced Configuration

#### Custom Configuration File

Edit `/etc/mtproxy/config.yaml`:

```yaml
port: 443
stats_port: 8888
secrets:
  - "dd0123456789abcdef0123456789abcdef"
workers: 2
obfuscation_enabled: true
obfuscation_mode: "aggressive"
faketls_enabled: true
```

Apply changes:
```bash
sudo systemctl restart mtproxy
```

#### Multiple Secrets

Add multiple secrets for different users/groups:

```yaml
secrets:
  - "dd0123456789abcdef0123456789abcdef"  # Main secret
  - "ddabcdef0123456789abcdef01234567"  # Alternative secret
```

#### Domain Fronting with TLS

1. Point a domain to your server
2. Run the installer:

```bash
sudo mtpp
# Select "Set Domain Fronting"
# Enter domain and email for Let's Encrypt
```

3. Certificate will be obtained automatically

### Security Hardening

#### 1. Limit Access to Stats Port

Edit `/etc/systemd/system/mtproxy.service`:

```ini
ExecStart=/opt/mtproxy/mtproto-proxy ... -p 127.0.0.1:8888 ...
```

#### 2. Enable SELinux (RHEL/CentOS)

```bash
sudo setenforce 1
# Configure SELinux policies as needed
```

#### 3. Regular Updates

```bash
# Update proxy
sudo mtpp update

# Update system
sudo apt update && sudo apt upgrade  # Ubuntu/Debian
sudo yum update                       # CentOS/RHEL
```

#### 4. Monitor Logs

Set up log monitoring and alerting:

```bash
sudo journalctl -u mtproxy -f
```

### Backup and Restore

#### Backup Configuration

```bash
sudo tar -czf mtproxy-backup.tar.gz \
  /etc/mtproxy \
  /opt/mtproxy \
  /etc/systemd/system/mtproxy.service
```

#### Restore Configuration

```bash
sudo tar -xzf mtproxy-backup.tar.gz -C /
sudo systemctl daemon-reload
sudo systemctl restart mtproxy
```

### Uninstallation

```bash
sudo mtpp uninstall
```

This will:
- Stop the service
- Remove systemd unit
- Delete installation directories
- Remove configuration files

### Next Steps

- [Configuration Guide](CONFIGURATION.md)
- [Troubleshooting Guide](TROUBLESHOOTING.md)
- [Performance Tuning](PERFORMANCE.md)
- [Security Best Practices](SECURITY.md)

