# Troubleshooting Guide

Common issues and solutions for MTProto Proxy Enhanced (MTPP).

## Installation Issues

### Go Not Found

**Error**: `command not found: go`

**Solution**:
```bash
# The install.sh script should install Go automatically
# If it fails, manually install:
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
```

### Permission Denied

**Error**: `Permission denied` or `must be run as root`

**Solution**:
```bash
# Always run with sudo
sudo mtpp
```

### Build Dependencies Missing

**Error**: Build fails with missing headers

**Solution**:
```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install build-essential libssl-dev zlib1g-dev

# CentOS/RHEL
sudo yum groupinstall "Development Tools"
sudo yum install openssl-devel zlib-devel
```

### Port Already in Use

**Error**: `bind: address already in use`

**Solution**:
```bash
# Find what's using the port
sudo lsof -i :443

# Option 1: Kill the process
sudo kill -9 PID

# Option 2: Use a different port
sudo mtpp
# Select "Configure" and change port
```

## Service Issues

### Service Won't Start

**Check status**:
```bash
sudo systemctl status mtproxy
sudo journalctl -u mtproxy -xe
```

**Common causes**:

1. **Invalid configuration**:
```bash
# Check config syntax
cat /etc/mtproxy/config.yaml

# Regenerate config
sudo mtpp config
```

2. **Missing files**:
```bash
# Check required files exist
ls -la /etc/mtproxy/
ls -la /opt/mtproxy/

# Reinstall if missing
sudo mtpp uninstall
sudo mtpp install
```

3. **User doesn't exist**:
```bash
# Check if mtproxy user exists
id mtproxy

# Recreate user if needed
sudo useradd --system --no-create-home --shell /bin/false mtproxy
```

### Service Stops Unexpectedly

**Check logs**:
```bash
sudo journalctl -u mtproxy --since "1 hour ago"
```

**Common causes**:

1. **Out of memory**:
```bash
# Check system memory
free -h

# Reduce workers in config
sudo mtpp config
# Set workers to 1
```

2. **Crashed binary**:
```bash
# Check for core dumps
ls /tmp/core.*

# Update to latest version
sudo mtpp update
```

3. **Configuration error**:
```bash
# Validate config
/opt/mtproxy/mtproto-proxy --help

# Test with minimal config
sudo systemctl stop mtproxy
sudo -u mtproxy /opt/mtproxy/mtproto-proxy -u mtproxy -p 8888 -H 443 -S <secret> --aes-pwd /etc/mtproxy/proxy-secret /etc/mtproxy/proxy-multi.conf -M 1
```

## Connection Issues

### Can't Connect from Client

**Diagnosis steps**:

1. **Verify service is running**:
```bash
sudo systemctl status mtproxy
```

2. **Check firewall**:
```bash
# UFW (Ubuntu/Debian)
sudo ufw status
sudo ufw allow 443/tcp

# Firewalld (CentOS/RHEL)
sudo firewall-cmd --list-all
sudo firewall-cmd --permanent --add-port=443/tcp
sudo firewall-cmd --reload

# iptables
sudo iptables -L -n | grep 443
```

3. **Verify port is listening**:
```bash
sudo netstat -tlnp | grep 443
# or
sudo ss -tlnp | grep 443
```

4. **Test from server**:
```bash
telnet localhost 443
```

5. **Check from remote**:
```bash
# From another machine
telnet YOUR_SERVER_IP 443
```

### Connection Drops Frequently

**Solutions**:

1. **Update Telegram configs**:
```bash
sudo mtpp update
```

2. **Check network stability**:
```bash
# Monitor packet loss
ping -c 100 YOUR_SERVER_IP

# Check network errors
ifconfig  # Look for errors and dropped packets
```

3. **Increase timeout values**:
Edit systemd service to add timeout:
```bash
sudo systemctl edit mtproxy
```

Add:
```ini
[Service]
TimeoutStopSec=30
Restart=always
RestartSec=10
```

### Slow Connection

**Performance tuning**:

1. **Increase workers**:
```bash
# Edit config
sudo nano /etc/mtproxy/config.yaml

# Set workers to number of CPU cores
workers: 4

# Restart
sudo systemctl restart mtproxy
```

2. **Check server resources**:
```bash
# CPU usage
top

# Memory usage
free -h

# Disk I/O
iostat -x 1 5
```

3. **Network optimization**:
```bash
# Check network settings
sysctl net.ipv4.tcp_congestion_control

# Optimize if needed (add to /etc/sysctl.conf)
net.ipv4.tcp_congestion_control=bbr
net.core.rmem_max=16777216
net.core.wmem_max=16777216

# Apply
sudo sysctl -p
```

## Configuration Issues

### Invalid Secret

**Error**: Secret not working

**Solution**:
```bash
# Generate new secret
head -c 16 /dev/urandom | xxd -ps

# For FakeTLS, add dd prefix
# Example: dd0123456789abcdef0123456789abcdef

# Add to config
sudo nano /etc/mtproxy/config.yaml

# Restart service
sudo systemctl restart mtproxy
```

### Can't Update Config

**Error**: Config validation fails

**Solution**:
```bash
# Check YAML syntax
cat /etc/mtproxy/config.yaml

# Common issues:
# - Incorrect indentation (use spaces, not tabs)
# - Missing quotes around strings
# - Invalid port numbers (1-65535)

# Restore from backup
sudo cp /etc/mtproxy/config.yaml.backup /etc/mtproxy/config.yaml

# Or regenerate
sudo mtpp config
```

## TLS/Certificate Issues

### Certificate Obtainment Fails

**Error**: Let's Encrypt certificate request fails

**Solutions**:

1. **Verify domain points to server**:
```bash
nslookup YOUR_DOMAIN
# Should return your server IP
```

2. **Stop services on port 80**:
```bash
# Certbot needs port 80 for validation
sudo systemctl stop nginx  # or apache2
sudo certbot certonly --standalone -d YOUR_DOMAIN
sudo systemctl start nginx
```

3. **Check firewall allows port 80**:
```bash
sudo ufw allow 80/tcp
sudo firewall-cmd --permanent --add-port=80/tcp
sudo firewall-cmd --reload
```

### Certificate Expired

**Solution**:
```bash
# Renew certificate
sudo certbot renew

# Or use mtpp
sudo mtpp
# Select TLS management option

# Restart service
sudo systemctl restart mtproxy
```

## Update Issues

### Update Fails

**Error**: Update process fails

**Solutions**:

1. **Check internet connection**:
```bash
ping -c 4 github.com
```

2. **Clean build**:
```bash
sudo rm -rf /opt/mtproxy/MTProxy
sudo mtpp update
```

3. **Reinstall if necessary**:
```bash
# Backup config
sudo cp /etc/mtproxy/config.yaml ~/mtproxy-config-backup.yaml

# Uninstall and reinstall
sudo mtpp uninstall
sudo mtpp install

# Restore config
sudo cp ~/mtproxy-config-backup.yaml /etc/mtproxy/config.yaml
sudo systemctl restart mtproxy
```

## Uninstall Issues

### Uninstall Incomplete

**Manual cleanup**:
```bash
# Stop and disable service
sudo systemctl stop mtproxy
sudo systemctl disable mtproxy

# Remove service file
sudo rm /etc/systemd/system/mtproxy.service
sudo systemctl daemon-reload

# Remove directories
sudo rm -rf /opt/mtproxy
sudo rm -rf /etc/mtproxy
sudo rm -rf /var/log/mtproxy

# Remove user
sudo userdel mtproxy

# Remove binary
sudo rm /usr/local/bin/mtpp
```

## Diagnostic Commands

### Check Installation

```bash
# Check if binary exists
which mtpp
ls -la /usr/local/bin/mtpp

# Check MTProxy binary
ls -la /opt/mtproxy/mtproto-proxy

# Check configuration
cat /etc/mtproxy/config.yaml

# Check service file
cat /etc/systemd/system/mtproxy.service
```

### Check Service Health

```bash
# Service status
sudo systemctl status mtproxy

# Service logs (last 100 lines)
sudo journalctl -u mtproxy -n 100

# Live logs
sudo journalctl -u mtproxy -f

# Check if process is running
ps aux | grep mtproto-proxy

# Check listening ports
sudo ss -tlnp | grep mtproto
```

### Check Network

```bash
# Listening ports
sudo netstat -tlnp | grep mtproto

# Active connections
sudo netstat -anp | grep :443

# Firewall status
sudo ufw status verbose  # Ubuntu/Debian
sudo firewall-cmd --list-all  # CentOS/RHEL
sudo iptables -L -n -v  # Direct iptables
```

### Check Resources

```bash
# CPU and memory usage
top -p $(pgrep mtproto-proxy)

# Detailed resource usage
pidstat -r -u -d -p $(pgrep mtproto-proxy) 1

# Open files
sudo lsof -p $(pgrep mtproto-proxy)

# System resources
free -h
df -h
```

## Getting More Help

### Enable Debug Logging

```bash
# Edit service to add debug flag
sudo systemctl edit mtproto xy

# Add debug options in ExecStart line
# (consult MTProxy documentation for debug flags)

# Restart
sudo systemctl restart mtproxy

# Watch debug logs
sudo journalctl -u mtproxy -f
```

### Collect Diagnostic Information

```bash
# Create diagnostic report
{
  echo "=== System Info ==="
  uname -a
  cat /etc/os-release
  
  echo -e "\n=== Service Status ==="
  systemctl status mtproxy
  
  echo -e "\n=== Recent Logs ==="
  journalctl -u mtproxy -n 50
  
  echo -e "\n=== Configuration ==="
  cat /etc/mtproxy/config.yaml
  
  echo -e "\n=== Network ==="
  ss -tlnp | grep mtproto
  
  echo -e "\n=== Resources ==="
  free -h
  df -h
} > ~/mtproxy-diagnostic.txt

# Review and share (remove sensitive data first!)
cat ~/mtproxy-diagnostic.txt
```

### Report Issues

When reporting issues, include:

1. OS and version
2. Installation method
3. Error messages (exact text)
4. Relevant log entries
5. Configuration (remove secrets!)
6. Steps to reproduce

**GitHub Issues**: https://github.com/magetaba/mtpp/issues

## Common Error Messages

### "Cannot allocate memory"

**Cause**: Server out of RAM

**Solution**: Upgrade server or reduce workers

### "Connection refused"

**Cause**: Service not running or firewall blocking

**Solution**: Start service and check firewall

### "Bad file descriptor"

**Cause**: File descriptor limit reached

**Solution**:
```bash
# Increase limits
sudo nano /etc/security/limits.conf

# Add:
mtproxy soft nofile 65536
mtproxy hard nofile 65536

# Restart service
```

### "Telegram server unreachable"

**Cause**: Network issues or outdated config

**Solution**:
```bash
# Update Telegram configs
sudo mtpp update

# Check DNS resolution
dig telegram.org

# Try different DNS
echo "nameserver 8.8.8.8" | sudo tee /etc/resolv.conf
```

---

Still having issues? Check the [FAQ](FAQ.md) or open an issue on GitHub!

