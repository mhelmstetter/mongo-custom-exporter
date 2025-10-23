# MongoDB Custom Exporter

A **custom Prometheus exporter** for monitoring MongoDB connection statistics in Grafana. This is **not a replacement** for the [official MongoDB Exporter](https://github.com/percona/mongodb_exporter) - it is designed to be used **in addition** to that for specialized connection monitoring needs.

This exporter provides connection counts aggregated by:
- **Application name** (`appName` parameter from connection string or driver API)
- **User** (MongoDB user from `effectiveUsers`)
- **Driver** (driver name and version from `clientMetadata`)

## Current Architecture

```
MongoDB Server
    ↓ $currentOp aggregation
MongoDB Connections Exporter (Port 9218)
    ↓ scrapes every 1 minute
Prometheus (Port 9090)
    ↓ PromQL queries
Grafana (Port 3000)
```

## Quick Start (Docker) 🐳

**Docker is the easiest way to get started** - no need to manually build or install dependencies!

The Dockerfile automatically compiles the Go exporter, so you can skip all build steps.

**Note:** This Docker setup only runs the exporter. You'll need to configure your own Prometheus instance to scrape `http://localhost:9218/metrics` and your own Grafana for visualization.

### Quick Start with Docker Compose

```bash
# Clone the repository
git clone https://github.com/yourusername/mongo-custom-exporter.git
cd mongo-custom-exporter

# Create .env file with your MongoDB URI
cp .env.example .env
nano .env  # Edit and add your MongoDB connection string

# Start the exporter
docker-compose up -d

# Check if exporter is running
docker-compose ps

# View logs
docker-compose logs -f mongodb-exporter

# Test the exporter
curl http://localhost:9218/metrics | grep mongodb_connections
```

The exporter will be available at:
- **Exporter metrics**: http://localhost:9218/metrics

**Next steps:** Configure your Prometheus to scrape the exporter (see prometheus.yml example below).

### Run with Docker (without compose)

To run the exporter directly with Docker:

```bash
# Build the image
docker build -t mongodb-exporter .

# Run the container
docker run -d \
  --name mongodb-exporter \
  -p 9218:9218 \
  -e MONGODB_URI="mongodb+srv://user:pass@cluster.mongodb.net/" \
  mongodb-exporter

# View metrics
curl http://localhost:9218/metrics | grep mongodb_connections

# View logs
docker logs -f mongodb-exporter
```

### Docker Management

```bash
# Stop the exporter
docker-compose down

# Restart the exporter
docker-compose restart mongodb-exporter

# View logs
docker-compose logs -f

# Rebuild after code changes
docker-compose up -d --build
```

### Using Podman Instead of Docker

Podman is a daemonless, rootless container engine that's compatible with Docker. To use Podman:

**Install podman-compose:**
```bash
# Fedora/RHEL
sudo dnf install podman-compose

# Ubuntu/Debian (via pip)
pip3 install podman-compose

# macOS
brew install podman-compose
```

**Use the same commands, just replace `docker` with `podman`:**
```bash
# Build and run with podman-compose
podman-compose up -d

# View logs
podman-compose logs -f

# Stop services
podman-compose down

# Or run the exporter directly with podman
podman build -t mongodb-exporter .
podman run -d \
  --name mongodb-exporter \
  -p 9218:9218 \
  -e MONGODB_URI="mongodb+srv://user:pass@cluster.mongodb.net/" \
  mongodb-exporter
```

**Note:** Podman runs rootless by default (more secure). If you encounter port binding issues with ports < 1024, either:
- Use ports >= 1024 (like our 9218, 9090, 3000)
- Or run with `sudo` for privileged ports

### Configuring Prometheus

After running the exporter (via Docker or manually), configure your Prometheus instance to scrape it. Add this to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: "mongodb-connections"
    scrape_interval: 1m
    static_configs:
      - targets: ["localhost:9218"]
```

If Prometheus is running in Docker on the same machine, use `host.docker.internal:9218` instead of `localhost:9218` (or use Docker networking).

A sample `prometheus.yml` is included in this repo for reference.

## Quick Start (Manual Installation)

For manual installation without Docker, you'll need to build the exporter yourself:

```bash
cd exporter
go build -o mongo-custom-exporter main.go

# Configure MongoDB connection
echo 'MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net/' > .env

# Start the exporter
./start-exporter.sh

# Install and start Prometheus
brew install prometheus
brew services start prometheus

# Access Prometheus UI
open http://localhost:9090
```

## Installation (Linux)

### Automated Installation

The easiest way to install on Linux is using the automated install script, which sets up the exporter as a systemd service:

```bash
# Clone the repository
git clone https://github.com/yourusername/mongo-custom-exporter.git
cd mongo-custom-exporter

# Run the installer (requires sudo)
sudo ./install-linux.sh
```

The installer will:
- Build the exporter binary
- Create a dedicated system user
- Install to `/opt/mongodb-exporter`
- Set up a systemd service
- Configure the service to start at boot

**Requirements:** This script requires systemd (supported on Amazon Linux 2, Amazon Linux 2023, RHEL/CentOS 7+, Ubuntu 16.04+, Debian 8+).

**For non-systemd systems** (Alpine Linux, older distributions): Follow the manual installation below and use your system's init system (OpenRC, SysV init, etc.) to create a service, or run the exporter manually with `start-exporter.sh`.

### Manual Installation (Linux)

If you prefer manual installation:

```bash
# Build the exporter
cd exporter
go build -o mongo-custom-exporter main.go

# Create installation directory
sudo mkdir -p /opt/mongodb-exporter
sudo cp mongo-custom-exporter /opt/mongodb-exporter/
sudo cp start-exporter.sh /opt/mongodb-exporter/

# Configure MongoDB connection
echo 'MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net/' | sudo tee /opt/mongodb-exporter/.env

# Create systemd service
sudo tee /etc/systemd/system/mongodb-exporter.service > /dev/null << 'EOF'
[Unit]
Description=MongoDB Connections Prometheus Exporter
After=network.target

[Service]
Type=simple
User=mongodb-exporter
Group=mongodb-exporter
WorkingDirectory=/opt/mongodb-exporter
EnvironmentFile=/opt/mongodb-exporter/.env
ExecStart=/opt/mongodb-exporter/mongo-custom-exporter -mongodb.uri=${MONGODB_URI} -web.listen-address=:9218
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF

# Create service user
sudo useradd --system --no-create-home --shell /bin/false mongodb-exporter

# Set permissions
sudo chown -R mongodb-exporter:mongodb-exporter /opt/mongodb-exporter
sudo chmod 600 /opt/mongodb-exporter/.env

# Enable and start the service
sudo systemctl daemon-reload
sudo systemctl enable mongodb-exporter
sudo systemctl start mongodb-exporter

# Check status
sudo systemctl status mongodb-exporter
```

### Running Without systemd

For systems without systemd (Alpine Linux, Docker containers, etc.), you can run the exporter directly:

```bash
# Build the exporter
cd exporter
go build -o mongo-custom-exporter main.go

# Create .env file
echo 'MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net/' > .env

# Run directly
./start-exporter.sh

# Or run in the background
nohup ./start-exporter.sh > exporter.log 2>&1 &

# Or run with screen/tmux for persistence
screen -dmS mongodb-exporter ./start-exporter.sh
```

For automatic startup on non-systemd systems, consult your init system's documentation (e.g., `/etc/init.d/` for SysV init, `/etc/init.d/` or `rc-update` for OpenRC).

## Features

- **Connection Metrics**: Monitor total, active, and inactive connections
- **Multiple Aggregation Views**:
  - By application name (appName)
  - By user (effectiveUsers)
  - By driver (driver name and version)
- **Real-time Monitoring**: Configurable scrape intervals (default: 1 minute)
- **Atlas Support**: Works with MongoDB Atlas and self-hosted clusters

## Metrics Provided

### By Application Name

| Metric | Description |
|--------|-------------|
| `mongodb_connections_total{appName="..."}` | Total connections per application |
| `mongodb_connections_active{appName="..."}` | Active connections per application |
| `mongodb_connections_inactive{appName="..."}` | Inactive connections per application |

### By User

| Metric | Description |
|--------|-------------|
| `mongodb_connections_by_user_total{user="..."}` | Total connections per user |
| `mongodb_connections_by_user_active{user="..."}` | Active connections per user |
| `mongodb_connections_by_user_inactive{user="..."}` | Inactive connections per user |

### By Driver

| Metric | Description |
|--------|-------------|
| `mongodb_connections_by_driver_total{driver_name="...", driver_version="..."}` | Total connections per driver |
| `mongodb_connections_by_driver_active{driver_name="...", driver_version="..."}` | Active connections per driver |
| `mongodb_connections_by_driver_inactive{driver_name="...", driver_version="..."}` | Inactive connections per driver |

## Example PromQL Queries

### By Application Name

```promql
# Total connections by application
mongodb_connections_total

# Top 10 applications by connections
topk(10, mongodb_connections_total)

# Total connections across all apps
sum(mongodb_connections_total)

# Connection rate of change
rate(mongodb_connections_total[5m])

# All metrics (total, active, inactive) for top 10 apps
topk(10, {__name__=~"mongodb_connections_(total|active|inactive)"})
```

### By User

```promql
# Total connections by user
mongodb_connections_by_user_total

# Top 10 users by connection count
topk(10, mongodb_connections_by_user_total)

# Active connections for a specific user
mongodb_connections_by_user_active{user="myuser"}

# Total active connections across all users
sum(mongodb_connections_by_user_active)
```

### By Driver

```promql
# Total connections by driver
mongodb_connections_by_driver_total

# Connections for a specific driver version
mongodb_connections_by_driver_total{driver_name="MongoDB Internal Client", driver_version="4.4.29"}

# All connections grouped by driver name (sum across versions)
sum by (driver_name) (mongodb_connections_by_driver_total)

# Top 10 driver versions by connection count
topk(10, mongodb_connections_by_driver_total)

# Active connections for Node.js drivers
mongodb_connections_by_driver_active{driver_name=~".*Node.*"}
```


## MongoDB Query Details

The exporter uses MongoDB's `$currentOp` aggregation:

```javascript
db.adminCommand({
  aggregate: 1,
  pipeline: [
    {
      $currentOp: {
        allUsers: true,
        idleConnections: true,
        idleCursors: true,
        idleSessions: true,
        localOps: true
      }
    },
    {
      $match: {
        ns: { $nin: ["", "admin.$cmd", "local.oplog.rs"] }
      }
    }
  ]
})
```

## Project Structure

```
mongo-custom-exporter/
├── exporter/                      # ⭐ Prometheus exporter
│   ├── main.go                   # Exporter source code
│   ├── README.md                 # Detailed setup guide
│   ├── mongo-custom-exporter  # Compiled binary
│   ├── start-exporter.sh         # Startup script
│   └── .env                      # MongoDB credentials (not in git)
├── dashboards/                   # Grafana dashboards
│   └── mongo-dashboard.json      # Main dashboard
├── Dockerfile                    # Docker image definition
├── docker-compose.yml            # Complete monitoring stack
├── prometheus.yml                # Prometheus configuration
├── .env.example                  # Environment variables template
├── install-linux.sh              # Linux installation script
└── README.md                     # This file
```

## Development

### Modifying the Exporter

```bash
cd exporter

# Edit main.go
nano main.go

# Rebuild
go build -o mongo-custom-exporter main.go

# Restart the service (Linux)
sudo systemctl restart mongodb-exporter

# Or restart the service (macOS)
launchctl unload ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist
launchctl load ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# Or run manually for testing
./mongo-custom-exporter -mongodb.uri="mongodb://..." -web.listen-address=":9218"
```

### Testing Metrics

```bash
# Check if exporter is running
curl http://localhost:9218/

# View raw metrics
curl http://localhost:9218/metrics | grep mongodb_connections

# Query via Prometheus
curl 'http://localhost:9090/api/v1/query?query=mongodb_connections_total'
```

## Service Management

### Linux (systemd)

```bash
# Check status
sudo systemctl status mongodb-exporter

# View logs
sudo journalctl -u mongodb-exporter -f

# Stop service
sudo systemctl stop mongodb-exporter

# Start service
sudo systemctl start mongodb-exporter

# Restart service
sudo systemctl restart mongodb-exporter

# Disable auto-start
sudo systemctl disable mongodb-exporter

# Update MongoDB URI
sudo nano /opt/mongodb-exporter/.env
sudo systemctl restart mongodb-exporter
```

### macOS (LaunchAgent)

```bash
# Check status
launchctl list | grep mongodb

# Stop service
launchctl unload ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# Start service
launchctl load ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# View logs
tail -f ~/git/mongo-custom-exporter/exporter/exporter.log
```

## Requirements

### For Container Installation
- **Docker** and **Docker Compose** (or **Podman** and **podman-compose**) - Simplest option, includes everything

### For Manual Installation
- **Go 1.21+** - For building the exporter
- **Prometheus** - For storing metrics
- **Grafana 8.0+** - For visualization
- **MongoDB connection** - Atlas or self-hosted with read permissions

## Grafana Dashboard

### Importing the Dashboard

A pre-configured dashboard is included at `dashboards/mongo-dashboard.json`.

**To import:**
1. In Grafana, navigate to **Dashboards** → **Import** (or click the **+** icon → **Import**)
2. Click **Upload JSON file** and select `dashboards/mongo-dashboard.json`
3. Select your Prometheus datasource when prompted
4. Click **Import**

### Dashboard Features

The dashboard includes 4 panels:

1. **MongoDB Total Connections by appName** - Top 15 applications with logarithmic scale for better visualization
2. **MongoDB Active Connections by appName** - Top 10 applications with active connection counts
3. **MongoDB Total Connections by User** - Top 10 users by connection count
4. **MongoDB Total Connections by Driver** - Top 10 driver versions by connection count

All panels include:
- **Time series visualization** showing connection trends over time
- **Clean legend labels** displaying relevant identifiers
- **Real-time updates** as Prometheus scrapes new data

### Customizing the Dashboard

After import, you can customize the dashboard:
- Adjust the number of top items shown with `topk(N, ...)` (currently 15 for appName total, 10 for others)
- Change the time range
- Modify the scale (log vs linear)
- Add additional panels for active/inactive breakdowns
- Filter by specific users, drivers, or applications
- Add panels for combined views (e.g., user + application)

### Exporting Your Dashboard

To export a modified dashboard:
1. Open the dashboard in Grafana
2. Click the **Share** icon in the top right
3. Go to the **Export** tab
4. Click **Save to file** or **View JSON**
5. Save to `dashboards/mongo-dashboard.json`

## Related Projects

- [CurrentOpAnalyzer](https://github.com/mongodb/mongo-util) - Original Java tool
- [MongoDB Exporter](https://github.com/percona/mongodb_exporter) - MongoDB server metrics

## License

See LICENSE file for details.
