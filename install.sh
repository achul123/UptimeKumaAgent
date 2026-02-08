#!/bin/bash
# Uptime Kuma Agent Installer
# ===========================
# One-liner installation:
#   curl -sSL https://raw.githubusercontent.com/achul123/UptimeKumaAgent/main/install.sh | bash
#
# Or with custom push URL:
#   curl -sSL ... | bash -s -- --url "https://status.example.com/api/push/TOKEN"

set -e

# Configuration
REPO="achul123/UptimeKumaAgent"
INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/uptime-kuma-agent"
SERVICE_NAME="uptime-kuma-agent"
BINARY_NAME="uptime-kuma-agent"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# Detect architecture
detect_arch() {
    local arch=$(uname -m)
    case $arch in
        x86_64|amd64)
            echo "linux-amd64"
            ;;
        aarch64|arm64)
            echo "linux-arm64"
            ;;
        armv7l|armhf)
            echo "linux-armv7"
            ;;
        *)
            log_error "Unsupported architecture: $arch"
            exit 1
            ;;
    esac
}

# Check if running as root
check_root() {
    if [ "$EUID" -ne 0 ]; then
        log_error "Please run as root or with sudo"
        exit 1
    fi
}

# Parse arguments
PUSH_URL=""
INTERVAL="60s"
while [[ $# -gt 0 ]]; do
    case $1 in
        --url)
            PUSH_URL="$2"
            shift 2
            ;;
        --interval)
            INTERVAL="$2"
            shift 2
            ;;
        *)
            shift
            ;;
    esac
done

main() {
    check_root
    
    log_info "Uptime Kuma Agent Installer"
    log_info "==========================="
    
    # Detect architecture
    ARCH=$(detect_arch)
    log_info "Detected architecture: $ARCH"
    
    # Get latest release
    log_info "Fetching latest release..."
    LATEST_VERSION=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    
    if [ -z "$LATEST_VERSION" ]; then
        log_warn "Could not fetch latest version, using 'latest'"
        DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${BINARY_NAME}-${ARCH}"
    else
        log_info "Latest version: $LATEST_VERSION"
        DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${LATEST_VERSION}/${BINARY_NAME}-${ARCH}"
    fi
    
    # Download binary
    log_info "Downloading from: $DOWNLOAD_URL"
    TMP_FILE=$(mktemp)
    if ! curl -fsSL "$DOWNLOAD_URL" -o "$TMP_FILE"; then
        log_error "Failed to download binary"
        log_info "You can build manually: git clone && make linux-amd64"
        rm -f "$TMP_FILE"
        exit 1
    fi
    
    # Install binary
    chmod +x "$TMP_FILE"
    mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"
    log_info "Installed binary to ${INSTALL_DIR}/${BINARY_NAME}"
    
    # Create config directory
    mkdir -p "$CONFIG_DIR"
    
    # Create config file if it doesn't exist
    if [ ! -f "${CONFIG_DIR}/config.yaml" ]; then
        if [ -n "$PUSH_URL" ]; then
            cat > "${CONFIG_DIR}/config.yaml" << EOF
# Uptime Kuma Agent Configuration
log_level: info

monitors:
  - name: "Server Monitor"
    push_url: "${PUSH_URL}"
    interval: ${INTERVAL}
    timeout: 10s
EOF
            log_info "Created config with provided URL"
        else
            cat > "${CONFIG_DIR}/config.yaml" << 'EOF'
# Uptime Kuma Agent Configuration
# Edit this file with your Uptime Kuma push URL
log_level: info

monitors:
  - name: "My Server"
    push_url: "https://status.example.com/api/push/YOUR_TOKEN_HERE"
    interval: 60s
    timeout: 10s
EOF
            log_warn "Created sample config at ${CONFIG_DIR}/config.yaml"
            log_warn "Please edit it with your Uptime Kuma push URL!"
        fi
    else
        log_info "Config file already exists, keeping it"
    fi
    
    # Create systemd service
    cat > "/etc/systemd/system/${SERVICE_NAME}.service" << EOF
[Unit]
Description=Uptime Kuma Push Agent
Documentation=https://github.com/${REPO}
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/${BINARY_NAME} -config ${CONFIG_DIR}/config.yaml
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

# Security hardening
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectControlGroups=true

[Install]
WantedBy=multi-user.target
EOF
    
    log_info "Created systemd service"
    
    # Reload systemd
    systemctl daemon-reload
    
    # Enable and start service if config has real URL
    if [ -n "$PUSH_URL" ]; then
        systemctl enable "$SERVICE_NAME"
        systemctl start "$SERVICE_NAME"
        log_info "Service enabled and started"
    else
        log_warn "Service created but not started"
        log_warn "Edit ${CONFIG_DIR}/config.yaml then run:"
        log_warn "  systemctl enable --now ${SERVICE_NAME}"
    fi
    
    echo ""
    log_info "Installation complete!"
    echo ""
    echo "Commands:"
    echo "  systemctl status ${SERVICE_NAME}    # Check status"
    echo "  systemctl restart ${SERVICE_NAME}   # Restart"
    echo "  journalctl -u ${SERVICE_NAME} -f    # View logs"
    echo ""
    echo "Config: ${CONFIG_DIR}/config.yaml"
}

main "$@"
