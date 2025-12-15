# Quick Start Guide

Get your MTProto Telegram Proxy up and running in 5 minutes!

## Prerequisites

- Linux server (Ubuntu, Debian, CentOS, Rocky, Alma)
- Root/sudo access
- Public IP address
- Open port 443 (or your chosen port)

## Installation

### One-Line Install

```bash
curl -fsSL https://raw.githubusercontent.com/magetaba/mtpp/main/install.sh | sudo bash
```

### Or Clone and Install

```bash
git clone https://github.com/magetaba/mtpp.git
cd mtpp
sudo bash install.sh
```

## Setup

### 1. Run the Installer

```bash
sudo mtpp
```

### 2. Select "Install MTProto Proxy"

### 3. Configure Settings

You'll be asked:

- **Port**: Press Enter for default (443) or enter custom port
- **Workers**: Press Enter for default (1) or enter number of CPU cores
- **FakeTLS**: Select "Yes" for better obfuscation (recommended)

### 4. Wait for Installation

The installer will:
- Install dependencies (git, build tools, OpenSSL, zlib)
- Create system user
- Clone and build MTProxy
- Download Telegram configs
- Generate secrets
- Create systemd service

### 5. Start the Service

After installation, start the proxy:

```bash
sudo mtpp start
```

Or from the menu, select "Start Service"

## Getting Connection Info

Your connection details are displayed after installation:

```
Secret: dd0123456789abcdef0123456789abcdef
Connection link: tg://proxy?server=YOUR_IP&port=443&secret=dd0123...
```

## Share with Users

### Method 1: Connection Link

Share the `tg://proxy?...` link directly. Users can:
1. Click the link on their device
2. Telegram will prompt to add the proxy
3. Click "Connect"

### Method 2: QR Code

Generate a QR code from the link:

```bash
# Install qrencode
sudo apt install qrencode  # Ubuntu/Debian
sudo yum install qrencode  # CentOS/RHEL

# Generate QR code
qrencode -t ansiutf8 'tg://proxy?server=YOUR_IP&port=443&secret=dd0123...'
```

Users scan the QR code with Telegram mobile app.

### Method 3: Manual Configuration

Users can manually add proxy in Telegram:
1. Settings → Data and Storage → Proxy Settings
2. Add Proxy → MTProto
3. Enter:
   - Server: YOUR_IP
   - Port: 443
   - Secret: dd0123...

## Register with Telegram (Optional)

Get statistics and optional sponsored channels:

1. Contact [@MTProxybot](https://t.me/MTProxybot) on Telegram
2. Send your proxy link
3. Receive a proxy tag
4. Add to your proxy:

```bash
sudo mtpp
# Select "Setting Sponsored Channel"
# Enter the proxy tag from the bot
# Restart service
```

## Verify It's Working

### Check Service Status

```bash
sudo mtpp status
```

or

```bash
sudo systemctl status mtproxy
```

### Check Logs

```bash
sudo journalctl -u mtproxy -f
```

### Test from Stats Port

```bash
curl http://localhost:8888/stats
```

## Common Commands

```bash
# Interactive menu
sudo mtpp

# Direct commands
sudo mtpp start      # Start the proxy
sudo mtpp stop       # Stop the proxy
sudo mtpp restart    # Restart the proxy
sudo mtpp status     # Show status
sudo mtpp update     # Update proxy
sudo mtpp uninstall  # Remove proxy
```

## Firewall Configuration

### Ubuntu/Debian (UFW)

```bash
sudo ufw allow 443/tcp
sudo ufw reload
```

### CentOS/RHEL (firewalld)

```bash
sudo firewall-cmd --permanent --add-port=443/tcp
sudo firewall-cmd --reload
```

## Enable Auto-Start

```bash
sudo systemctl enable mtproxy
```

Now the proxy will start automatically after server reboot.

## Test with Telegram

1. Open Telegram on your device
2. Add the proxy using one of the methods above
3. Enable the proxy
4. Send a message - it should work!

## Troubleshooting

### "Service failed to start"

Check logs:
```bash
sudo journalctl -u mtproxy -xe
```

Common issues:
- Port already in use: Choose a different port
- Missing dependencies: Run installation again
- Permission issues: Ensure running as root

### "Can't connect from client"

1. Check firewall allows the port:
   ```bash
   sudo ufw status  # Ubuntu/Debian
   sudo firewall-cmd --list-all  # CentOS/RHEL
   ```

2. Verify service is running:
   ```bash
   sudo systemctl status mtproxy
   ```

3. Check correct IP and port in connection link

### "Connection is slow"

1. Increase workers:
   ```bash
   sudo mtpp
   # Select "Configure"
   # Increase workers to match CPU cores
   ```

2. Update Telegram configs:
   ```bash
   sudo mtpp update
   ```

## Next Steps

### Enhance Security

- Enable FakeTLS obfuscation (if not already enabled)
- Set up domain fronting with TLS certificate
- Configure firewall rules
- Regular updates

### Monitor

```bash
# View live logs
sudo journalctl -u mtproxy -f

# Check connection stats
curl http://localhost:8888/stats
```

### Multiple Secrets

Edit `/etc/mtproxy/config.yaml` to add more secrets:

```yaml
secrets:
  - "dd0123456789abcdef0123456789abcdef"  # Secret 1
  - "ddabcdef0123456789abcdef01234567"  # Secret 2
```

Restart service:
```bash
sudo mtpp restart
```

### Advanced Configuration

See full documentation:
- [Installation Guide](docs/INSTALLATION.md)
- [Architecture](Architecture.md)
- [Contributing](CONTRIBUTING.md)

## Getting Help

- 📖 Read full [README](README.md)
- 🐛 Report issues on GitHub
- 💬 Ask questions in GitHub Discussions
- 📧 Security issues: email privately

## Summary

You now have a working MTProto Telegram Proxy! 🎉

Key points:
- ✅ Proxy is running as a systemd service
- ✅ Auto-starts on server reboot (if enabled)
- ✅ FakeTLS obfuscation (if enabled) makes traffic harder to detect
- ✅ Users can connect using the link or QR code
- ✅ Easy to manage with `sudo mtpp` commands

Enjoy your private Telegram proxy!

