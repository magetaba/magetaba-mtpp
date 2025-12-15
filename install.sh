#!/bin/bash
# Bootstrap installer for MTProto Proxy Enhanced (MTPP)
# This script installs Go if needed and then builds/installs the main binary

set -e

REQUIRED_GO_VERSION="1.22"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="mtpp"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

echo_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

echo_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   echo_error "This script must be run as root (use sudo)"
   exit 1
fi

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$ID
else
    echo_error "Cannot detect OS"
    exit 1
fi

# Function to install Go
install_go() {
    echo_info "Installing Go ${REQUIRED_GO_VERSION}..."
    
    ARCH=$(uname -m)
    case $ARCH in
        x86_64)
            GO_ARCH="amd64"
            ;;
        aarch64)
            GO_ARCH="arm64"
            ;;
        *)
            echo_error "Unsupported architecture: $ARCH"
            exit 1
            ;;
    esac
    
    GO_VERSION="${REQUIRED_GO_VERSION}.0"
    GO_TARBALL="go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
    GO_URL="https://go.dev/dl/${GO_TARBALL}"
    
    echo_info "Downloading Go from ${GO_URL}..."
    cd /tmp
    wget -q "${GO_URL}" || curl -sLO "${GO_URL}"
    
    echo_info "Installing Go to /usr/local..."
    rm -rf /usr/local/go
    tar -C /usr/local -xzf "${GO_TARBALL}"
    
    # Add to PATH if not already there
    if ! grep -q "/usr/local/go/bin" /etc/profile; then
        echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
    fi
    
    export PATH=$PATH:/usr/local/go/bin
    
    rm -f "${GO_TARBALL}"
    
    echo_info "Go installed successfully: $(go version)"
}

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo_warn "Go is not installed"
    install_go
else
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    echo_info "Go is already installed: ${GO_VERSION}"
fi

# Build the MTPP binary
echo_info "Building MTPP..."
cd "$(dirname "$0")"

export PATH=$PATH:/usr/local/go/bin
go mod download
go build -v -ldflags="-s -w" -o "${BINARY_NAME}" ./cmd/mtpp

# Install the binary
echo_info "Installing ${BINARY_NAME} to ${INSTALL_DIR}..."
cp "${BINARY_NAME}" "${INSTALL_DIR}/"
chmod +x "${INSTALL_DIR}/${BINARY_NAME}"

# Clean up
rm -f "${BINARY_NAME}"

echo_info "Installation complete!"
echo ""
echo_info "Run 'sudo ${BINARY_NAME}' to start the interactive installer"

