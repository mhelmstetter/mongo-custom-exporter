# MongoDB Custom Exporter

A **custom Prometheus exporter** for monitoring MongoDB connection statistics in Grafana. This is **not a replacement** for the [official MongoDB Exporter](https://github.com/percona/mongodb_exporter) - it is designed to be used **in addition** to that for specialized connection monitoring needs.

Provides similar functionality to the CurrentOpAnalyzer Java tool.

## Current Architecture

```
MongoDB Atlas/Server
    ↓ $currentOp aggregation
MongoDB Connections Exporter (Port 9218)
    ↓ scrapes every 1 minute
Prometheus (Port 9090)
    ↓ PromQL queries
Grafana (Port 3000)
```

**This is a standard Prometheus exporter** - no custom Grafana plugins required!

## Why This Approach?

- ✅ **Persistent metrics** - Prometheus stores data (default: 15 days retention)
- ✅ **No plugin signing** - Uses Grafana's built-in Prometheus datasource
- ✅ **Standard architecture** - Follows Prometheus ecosystem best practices
- ✅ **Powerful queries** - Full PromQL support with aggregations
- ✅ **Portable** - Exporter can run anywhere, not tied to Grafana
- ✅ **Better performance** - Configurable scrape intervals (default: 1 minute)

## Quick Start

```bash
cd exporter
go build -o mongodb-connections-exporter main.go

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

**📖 Full documentation:** See [exporter/README.md](exporter/README.md)

## Features

- **Connection Metrics**: Monitor total, active, and inactive connections
- **Application Grouping**: Aggregate statistics by appName
- **Real-time Monitoring**: Configurable scrape intervals (default: 1 minute)
- **Compatible**: Matches CurrentOpAnalyzer behavior using `$currentOp` aggregation
- **Atlas Support**: Works with MongoDB Atlas and self-hosted clusters

## Metrics Provided

| Metric | Description |
|--------|-------------|
| `mongodb_connections_total{appName="..."}` | Total connections per application |
| `mongodb_connections_active{appName="..."}` | Active connections per application |
| `mongodb_connections_inactive{appName="..."}` | Inactive connections per application |

## Example PromQL Queries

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
        ns: { $nin: ["", "admin.$cmd", "local.oplog.rs"] },
        desc: { $regex: /^conn/ }  // Only connection operations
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
│   ├── mongodb-connections-exporter  # Compiled binary
│   ├── start-exporter.sh         # Startup script
│   └── .env                      # MongoDB credentials (not in git)
├── dashboards/                   # Grafana dashboards
│   └── mongodb-connections.json  # Main dashboard
└── README.md                     # This file
```

## Development

### Modifying the Exporter

```bash
cd exporter

# Edit main.go
nano main.go

# Rebuild
go build -o mongodb-connections-exporter main.go

# Restart the service
launchctl unload ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist
launchctl load ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# Or run manually for testing
./mongodb-connections-exporter -mongodb.uri="mongodb://..." -web.listen-address=":9218"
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

The exporter runs as a macOS LaunchAgent:

```bash
# Check status
launchctl list | grep mongodb

# Stop service
launchctl unload ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# Start service
launchctl load ~/Library/LaunchAgents/com.mongodb.connections-exporter.plist

# View logs
tail -f /Users/mh/git/mongo-custom-exporter/exporter/exporter.log
```

## Requirements

- **Go 1.21+** - For building the exporter
- **Prometheus** - For storing metrics (installed via Homebrew)
- **Grafana 8.0+** - For visualization
- **MongoDB connection** - Atlas or self-hosted with read permissions

## Grafana Dashboard

### Importing the Dashboard

A pre-configured dashboard is included at `dashboards/mongodb-connections.json`.

**To import:**
1. In Grafana, click the **+ icon** (Create) in the left sidebar
2. Select **Import dashboard**
3. Click **Upload JSON file** and select `dashboards/mongodb-connections.json`
4. Select your Prometheus datasource
5. Click **Import**

### Dashboard Features

The dashboard includes:
- **Total connections** by application
- **Active vs Inactive connections** breakdown
- **Top 10 applications** by connection count
- **Connection trends** over time
- Logarithmic scale for better visualization of varied ranges

### Exporting Your Dashboard

To export a modified dashboard:
1. Open the dashboard in Grafana
2. Click the **Settings** icon (⚙️) in the top right
3. Select **JSON Model** from the left menu
4. Click **Copy to Clipboard**
5. Save to `dashboards/mongodb-connections.json`

### Legend Customization
To show cleaner legend labels, use the **Legend** field in query options:
```
{{appName}}
```

Or with metric type:
```
{{appName}} - {{__name__ | reReplaceAll "mongodb_connections_" ""}}
```

## Related Projects

- [CurrentOpAnalyzer](https://github.com/mongodb/mongo-util) - Original Java tool
- [MongoDB Exporter](https://github.com/percona/mongodb_exporter) - MongoDB server metrics

## License

See LICENSE file for details.
