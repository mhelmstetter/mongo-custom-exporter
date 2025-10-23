#!/bin/bash
set -e

# MongoDB Connections Exporter - Linux Installation Script
# This script installs the exporter as a systemd service

INSTALL_DIR="/opt/mongodb-exporter"
SERVICE_NAME="mongodb-exporter"
SERVICE_USER="mongodb-exporter"
SERVICE_FILE="/etc/systemd/system/${SERVICE_NAME}.service"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}MongoDB Connections Exporter - Linux Installer${NC}"
echo "================================================"
echo

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}Error: This script must be run as root${NC}"
    echo "Please run: sudo $0"
    exit 1
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}Error: Go is not installed${NC}"
    echo "Please install Go 1.21+ first"
    exit 1
fi

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
EXPORTER_DIR="$SCRIPT_DIR/exporter"

# Check if exporter directory exists
if [ ! -d "$EXPORTER_DIR" ]; then
    echo -e "${RED}Error: exporter directory not found at $EXPORTER_DIR${NC}"
    exit 1
fi

echo -e "${YELLOW}Step 1:${NC} Building the exporter..."
cd "$EXPORTER_DIR"
go build -o mongo-custom-exporter main.go
echo -e "${GREEN}✓ Build successful${NC}"
echo

echo -e "${YELLOW}Step 2:${NC} Creating service user..."
if id "$SERVICE_USER" &>/dev/null; then
    echo "User $SERVICE_USER already exists"
else
    useradd --system --no-create-home --shell /bin/false "$SERVICE_USER"
    echo -e "${GREEN}✓ User $SERVICE_USER created${NC}"
fi
echo

echo -e "${YELLOW}Step 3:${NC} Creating installation directory..."
mkdir -p "$INSTALL_DIR"
echo -e "${GREEN}✓ Directory created: $INSTALL_DIR${NC}"
echo

echo -e "${YELLOW}Step 4:${NC} Copying files..."
cp "$EXPORTER_DIR/mongo-custom-exporter" "$INSTALL_DIR/"
cp "$EXPORTER_DIR/start-exporter.sh" "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/mongo-custom-exporter"
chmod +x "$INSTALL_DIR/start-exporter.sh"
echo -e "${GREEN}✓ Files copied${NC}"
echo

echo -e "${YELLOW}Step 5:${NC} Setting up MongoDB credentials..."
if [ -f "$INSTALL_DIR/.env" ]; then
    echo -e "${YELLOW}Warning: .env file already exists. Keeping existing configuration.${NC}"
else
    echo "Please enter your MongoDB connection URI:"
    read -r MONGODB_URI
    echo "MONGODB_URI=$MONGODB_URI" > "$INSTALL_DIR/.env"
    echo -e "${GREEN}✓ Configuration saved${NC}"
fi
echo

echo -e "${YELLOW}Step 6:${NC} Setting permissions..."
chown -R "$SERVICE_USER:$SERVICE_USER" "$INSTALL_DIR"
chmod 600 "$INSTALL_DIR/.env"
echo -e "${GREEN}✓ Permissions set${NC}"
echo

echo -e "${YELLOW}Step 7:${NC} Creating systemd service..."
cat > "$SERVICE_FILE" << EOF
[Unit]
Description=MongoDB Connections Prometheus Exporter
After=network.target

[Service]
Type=simple
User=$SERVICE_USER
Group=$SERVICE_USER
WorkingDirectory=$INSTALL_DIR
EnvironmentFile=$INSTALL_DIR/.env
ExecStart=$INSTALL_DIR/mongo-custom-exporter -mongodb.uri=\${MONGODB_URI} -web.listen-address=:9218
Restart=on-failure
RestartSec=5s

# Security settings
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=$INSTALL_DIR

[Install]
WantedBy=multi-user.target
EOF
echo -e "${GREEN}✓ Service file created: $SERVICE_FILE${NC}"
echo

echo -e "${YELLOW}Step 8:${NC} Enabling and starting service..."
systemctl daemon-reload
systemctl enable "$SERVICE_NAME"
systemctl start "$SERVICE_NAME"
echo -e "${GREEN}✓ Service enabled and started${NC}"
echo

echo -e "${GREEN}Installation complete!${NC}"
echo
echo "Service management commands:"
echo "  Check status:  sudo systemctl status $SERVICE_NAME"
echo "  View logs:     sudo journalctl -u $SERVICE_NAME -f"
echo "  Restart:       sudo systemctl restart $SERVICE_NAME"
echo "  Stop:          sudo systemctl stop $SERVICE_NAME"
echo "  Start:         sudo systemctl start $SERVICE_NAME"
echo
echo "To update MongoDB URI:"
echo "  1. Edit: sudo nano $INSTALL_DIR/.env"
echo "  2. Restart: sudo systemctl restart $SERVICE_NAME"
echo
echo "Testing the exporter:"
echo "  curl http://localhost:9218/metrics | grep mongodb_connections"
echo

# Test if the service is running
sleep 2
if systemctl is-active --quiet "$SERVICE_NAME"; then
    echo -e "${GREEN}✓ Service is running successfully!${NC}"
else
    echo -e "${RED}Warning: Service may not be running. Check logs with:${NC}"
    echo "  sudo journalctl -u $SERVICE_NAME -n 50"
fi
