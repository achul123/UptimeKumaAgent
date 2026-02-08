# Uptime Kuma Agent

Lightweight agent written in Go to send heartbeats to [Uptime Kuma](https://github.com/louislam/uptime-kuma) Push Monitors.

## Features

- **Multi-monitors**: Multiple push URLs supported simultaneously
- **Flexible Configuration**: YAML or Environment Variables
- **Automatic Retry**: Exponential backoff on failure
- **Lightweight**: Static binary < 7MB, ~5MB RAM usage
- **Secure**: Integrated systemd hardening
- **Multi-arch**: Linux amd64, arm64, armv7

## Quick Start

### One-liner (recommended)

```bash
curl -sSL https://raw.githubusercontent.com/achul123/UptimeKumaAgent/main/install.sh | sudo bash -s -- --url "https://status.example.com/api/push/YOUR_TOKEN"
```

### Manual Installation

```bash
# Download the binary
wget https://github.com/achul123/UptimeKumaAgent/releases/latest/download/uptime-kuma-agent-linux-amd64
chmod +x uptime-kuma-agent-linux-amd64
sudo mv uptime-kuma-agent-linux-amd64 /usr/local/bin/uptime-kuma-agent

# Create configuration
sudo mkdir -p /etc/uptime-kuma-agent
sudo nano /etc/uptime-kuma-agent/config.yaml

# Install the service
sudo cp uptime-kuma-agent.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now uptime-kuma-agent
```

## Configuration

### YAML File (recommended)

```yaml
# /etc/uptime-kuma-agent/config.yaml
log_level: info

monitors:
  - name: "Main Server"
    push_url: "https://status.example.com/api/push/YOUR_TOKEN"
    interval: 60s
    timeout: 10s
    
  - name: "Backup Server"
    push_url: "https://status.example.com/api/push/ANOTHER_TOKEN"
    interval: 30s
```

### Environment Variables

For a single monitor setup, you can use environment variables:

```bash
export UPTIME_KUMA_URL="https://status.example.com/api/push/YOUR_TOKEN"
export UPTIME_KUMA_INTERVAL="60s"  # optional, default: 60s
export UPTIME_KUMA_TIMEOUT="10s"   # optional, default: 10s
export UPTIME_KUMA_NAME="My Server" # optional

uptime-kuma-agent
```

## Usage

```bash
# Using config file
uptime-kuma-agent -config /path/to/config.yaml

# Using environment variables
UPTIME_KUMA_URL="https://..." uptime-kuma-agent

# Show version
uptime-kuma-agent -version
```

## Systemd Commands

```bash
# Check status
sudo systemctl status uptime-kuma-agent

# View real-time logs
sudo journalctl -u uptime-kuma-agent -f

# Restart
sudo systemctl restart uptime-kuma-agent

# Stop
sudo systemctl stop uptime-kuma-agent
```

## Build from Source

```bash
# Requirement: Go 1.21+
git clone https://github.com/achul123/UptimeKumaAgent.git
cd UptimeKumaAgent

# Build for current platform
make build

# Build for Linux (cross-compile)
make linux-amd64   # Standard VPS
make linux-arm64   # Raspberry Pi 4, AWS Graviton
make linux-arm     # Raspberry Pi 3

# Build all architectures
make release
```

## Uptime Kuma Setup

1. In Uptime Kuma, create a new monitor of type **"Push"**
2. Copy the push URL (e.g., `https://status.example.com/api/push/abc123`)
3. Set the interval in Uptime Kuma (should match the agent's interval)
4. Add the URL to the agent's configuration

## Architecture

```
UptimeKumaAgent/
├── cmd/agent/main.go       # Entry point
├── internal/
│   ├── config/config.go    # YAML + env parsing
│   ├── monitor/monitor.go  # Push loop orchestration
│   └── pusher/pusher.go    # HTTP client with retry
├── config.example.yaml
├── install.sh              # One-liner installer
├── Makefile
└── uptime-kuma-agent.service
```

## License

MIT

