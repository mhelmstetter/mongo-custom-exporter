# MongoDB Connections Exporter

A Prometheus exporter that monitors MongoDB connection statistics using the `$currentOp` aggregation. Provides metrics for total, active, and inactive connections grouped by application name.

## Architecture

```
MongoDB Atlas → Exporter (Port 9218) → Prometheus (Port 9090) → Grafana (Port 3000)
```

The exporter exposes metrics at `/metrics` endpoint which Prometheus scrapes at configured intervals.

## Prerequisites

- Go 1.21 or higher
- Homebrew (for macOS)
- MongoDB connection string
- Grafana running on port 3000

## Installation

### 1. Build the Exporter

```bash
cd /Users/mh/git/mongo-connections-analyzer/exporter

# Download dependencies
go mod download

# Build for macOS ARM64
GOOS=darwin GOARCH=arm64 go build -o mongodb-connections-exporter main.go
chmod +x mongodb-connections-exporter
```

### 2. Configure MongoDB Connection

Create a `.env` file with your MongoDB connection string:

```bash
cat > .env << 'EOF'
# MongoDB Connection URI - DO NOT COMMIT THIS FILE
MONGODB_URI=mongodb+srv://username:password@cluster.mongodb.net/
EOF
```

**⚠️ SECURITY WARNING:** Never commit the `.env` file or `start-exporter.sh` to version control. These files are already included in `.gitignore`.

### 3. Install Prometheus

```bash
# Install via Homebrew
brew install prometheus

# Verify installation
prometheus --version
```

### 4. Configure Prometheus

Edit the Prometheus configuration file:

```bash
# Configuration file location
nano /opt/homebrew/etc/prometheus.yml
```

Add the MongoDB connections scrape config:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: "prometheus"
    static_configs:
    - targets: ["localhost:9090"]

  - job_name: "mongodb-connections"
    scrape_interval: 1m
    static_configs:
    - targets: ["localhost:9218"]
```

## Running the Services

### Start the Exporter

**Option 1: Using the start script**

```bash
./start-exporter.sh
```

**Option 2: Directly with environment variable**

```bash
source .env
./mongodb-connections-exporter \
  -mongodb.uri="$MONGODB_URI" \
  -web.listen-address=":9218"
```

**Option 3: In the background**

```bash
source .env
./mongodb-connections-exporter \
  -mongodb.uri="$MONGODB_URI" \
  -web.listen-address=":9218" > exporter.log 2>&1 &
```

### Start Prometheus

```bash
# Start Prometheus as a service
brew services start prometheus

# Or run manually
prometheus --config.file=/opt/homebrew/etc/prometheus.yml
```

### Verify Services are Running

```bash
# Check exporter
curl http://localhost:9218/

# Check Prometheus
curl http://localhost:9090/

# View metrics
curl http://localhost:9218/metrics | grep mongodb_connections

# Check if Prometheus is scraping
curl -s http://localhost:9090/api/v1/targets | python3 -m json.tool
```

## Configure Grafana

### 1. Add Prometheus as Data Source

1. Open Grafana: http://localhost:3000
2. Navigate to **Connections** → **Data sources**
3. Click **Add data source**
4. Select **Prometheus**
5. Configure:
   - **Name**: `Prometheus`
   - **URL**: `http://localhost:9090`
   - **Access**: Server (default)
6. Click **Save & test**

### 2. Create Dashboard

Create a new dashboard and add panels with these queries:

**Total connections by application:**
```promql
mongodb_connections_total
```

**Active connections by application:**
```promql
mongodb_connections_active
```

**Inactive connections by application:**
```promql
mongodb_connections_inactive
```

**Top 10 applications by connection count:**
```promql
topk(10, mongodb_connections_total)
```

**Total connections across all applications:**
```promql
sum(mongodb_connections_total)
```

**Connection rate of change (5-minute average):**
```promql
rate(mongodb_connections_total[5m])
```

## Available Metrics

The exporter provides the following Prometheus metrics:

| Metric | Type | Description | Labels |
|--------|------|-------------|--------|
| `mongodb_connections_total` | Gauge | Total number of connections | `appName` |
| `mongodb_connections_active` | Gauge | Number of active connections | `appName` |
| `mongodb_connections_inactive` | Gauge | Number of inactive connections | `appName` |

### Example Metrics Output

```
# HELP mongodb_connections_total Total number of connections by application name
# TYPE mongodb_connections_total gauge
mongodb_connections_total{appName="myapp"} 1234
mongodb_connections_total{appName="(no appName)"} 5678

# HELP mongodb_connections_active Number of active connections by application name
# TYPE mongodb_connections_active gauge
mongodb_connections_active{appName="myapp"} 56
mongodb_connections_active{appName="(no appName)"} 123

# HELP mongodb_connections_inactive Number of inactive connections by application name
# TYPE mongodb_connections_inactive gauge
mongodb_connections_inactive{appName="myapp"} 1178
mongodb_connections_inactive{appName="(no appName)"} 5555
```

## Configuration Options

### Exporter Command-Line Flags

```bash
./mongodb-connections-exporter --help

Usage of ./mongodb-connections-exporter:
  -mongodb.uri string
    	MongoDB connection URI (required)
  -web.listen-address string
    	Address to listen on for web interface and telemetry (default ":9218")
```

### Prometheus Scrape Interval

The scrape interval determines how often the exporter queries MongoDB. Configured in `/opt/homebrew/etc/prometheus.yml`:

```yaml
- job_name: "mongodb-connections"
  scrape_interval: 1m    # Options: 30s, 1m, 5m, etc.
```

**Considerations:**
- **More frequent** (e.g., 30s): Better time resolution, more load on MongoDB
- **Less frequent** (e.g., 5m): Lower MongoDB load, less granular data

After changing the config, restart Prometheus:
```bash
brew services restart prometheus
```

## MongoDB Query Details

The exporter uses the following MongoDB aggregation pipeline:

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
  ],
  cursor: {}
})
```

This matches the behavior of the CurrentOpAnalyzer Java tool.

## Data Retention

Prometheus stores metrics with the following defaults:
- **Retention period**: 15 days (configurable)
- **Storage location**: `/opt/homebrew/var/prometheus`

To change retention, modify `/opt/homebrew/etc/prometheus.args`:
```
--storage.tsdb.retention.time=30d
```

## Troubleshooting

### Check Exporter Logs

```bash
# If running in background
tail -f exporter.log

# Check if exporter is responding
curl http://localhost:9218/metrics
```

### Check Prometheus Logs

```bash
# View error logs
tail -f /opt/homebrew/var/log/prometheus.err.log

# Check if target is up
curl -s http://localhost:9090/api/v1/targets | python3 -m json.tool
```

### Verify MongoDB Connection

```bash
# Test connection manually
./mongodb-connections-exporter -mongodb.uri="your-connection-string"
```

### Common Issues

**"MongoDB URI is required"**
- Ensure `.env` file exists with `MONGODB_URI` set
- Verify environment variable is loaded: `echo $MONGODB_URI`

**"Connection refused" to MongoDB**
- Check MongoDB connection string is correct
- Verify network connectivity to MongoDB Atlas
- Ensure IP whitelist includes your machine's IP

**Prometheus not scraping**
- Verify exporter is running: `curl http://localhost:9218/`
- Check Prometheus config: `cat /opt/homebrew/etc/prometheus.yml`
- Restart Prometheus: `brew services restart prometheus`

**No data in Grafana**
- Verify Prometheus datasource is configured correctly
- Test query in Prometheus UI: http://localhost:9090/graph
- Check time range in Grafana matches available data

## Process Management

### Check Running Services

```bash
# View all processes
ps aux | grep -E "prometheus|mongodb-connections-exporter" | grep -v grep

# Check Prometheus service status
brew services list | grep prometheus
```

### Stop Services

```bash
# Stop exporter (if running in background)
pkill mongodb-connections-exporter

# Stop Prometheus
brew services stop prometheus
```

### Restart Services

```bash
# Restart Prometheus
brew services restart prometheus

# Restart exporter
pkill mongodb-connections-exporter
source .env && ./mongodb-connections-exporter -mongodb.uri="$MONGODB_URI" > exporter.log 2>&1 &
```

## Security Best Practices

1. **Never commit credentials**: The `.env` file is in `.gitignore` - keep it that way
2. **Use secure connections**: Always use `mongodb+srv://` for Atlas connections
3. **Limit MongoDB user permissions**: Create a read-only user for monitoring
4. **Restrict exporter access**: Consider using firewall rules to limit access to port 9218
5. **Rotate credentials**: Periodically update MongoDB passwords

## Development

### Project Structure

```
exporter/
├── main.go                    # Exporter source code
├── go.mod                     # Go dependencies
├── go.sum                     # Go dependency checksums
├── mongodb-connections-exporter  # Compiled binary
├── start-exporter.sh         # Start script
├── .env                      # MongoDB credentials (not committed)
├── exporter.log             # Log file (when running in background)
└── README.md                # This file
```

### Modifying the Exporter

After making changes to `main.go`:

```bash
# Rebuild
GOOS=darwin GOARCH=arm64 go build -o mongodb-connections-exporter main.go

# Restart
pkill mongodb-connections-exporter
./start-exporter.sh
```

## License

See the main project LICENSE file.

## Related Components

- **Grafana Plugin**: `/Users/mh/git/mongo-connections-analyzer/pkg/` - Original datasource plugin (now deprecated in favor of Prometheus approach)
- **CurrentOpAnalyzer**: `/Users/mh/git/mongo-util/` - Original Java tool this exporter emulates
