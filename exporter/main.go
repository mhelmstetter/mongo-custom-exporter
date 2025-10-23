package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	mongoURI = flag.String("mongodb.uri", "", "MongoDB connection URI")
	listenAddress = flag.String("web.listen-address", ":9218", "Address to listen on for web interface and telemetry")
)

// Collector implements the Prometheus Collector interface
type Collector struct {
	client *mongo.Client

	totalConnections    *prometheus.Desc
	activeConnections   *prometheus.Desc
	inactiveConnections *prometheus.Desc
}

// NewCollector creates a new MongoDB connections collector
func NewCollector(client *mongo.Client) *Collector {
	return &Collector{
		client: client,
		totalConnections: prometheus.NewDesc(
			"mongodb_connections_total",
			"Total number of connections by application name",
			[]string{"appName"},
			nil,
		),
		activeConnections: prometheus.NewDesc(
			"mongodb_connections_active",
			"Number of active connections by application name",
			[]string{"appName"},
			nil,
		),
		inactiveConnections: prometheus.NewDesc(
			"mongodb_connections_inactive",
			"Number of inactive connections by application name",
			[]string{"appName"},
			nil,
		),
	}
}

// Describe implements the Prometheus Collector interface
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.totalConnections
	ch <- c.activeConnections
	ch <- c.inactiveConnections
}

// Collect implements the Prometheus Collector interface
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	operations, err := c.getCurrentOperations(ctx)
	if err != nil {
		log.Printf("Error getting current operations: %v", err)
		return
	}

	stats := c.aggregateByAppName(operations)

	for appName, s := range stats {
		ch <- prometheus.MustNewConstMetric(
			c.totalConnections,
			prometheus.GaugeValue,
			float64(s.totalCount),
			appName,
		)
		ch <- prometheus.MustNewConstMetric(
			c.activeConnections,
			prometheus.GaugeValue,
			float64(s.activeCount),
			appName,
		)
		ch <- prometheus.MustNewConstMetric(
			c.inactiveConnections,
			prometheus.GaugeValue,
			float64(s.inactiveCount),
			appName,
		)
	}
}

type connectionStats struct {
	totalCount    int
	activeCount   int
	inactiveCount int
}

func (c *Collector) getCurrentOperations(ctx context.Context) ([]bson.M, error) {
	db := c.client.Database("admin")

	pipeline := []bson.M{
		{
			"$currentOp": bson.M{
				"allUsers":        true,
				"idleConnections": true,
				"idleCursors":     true,
				"idleSessions":    true,
				"localOps":        true,
			},
		},
		{
			"$match": bson.M{
				"ns": bson.M{
					"$nin": []string{"", "admin.$cmd", "local.oplog.rs"},
				},
			},
		},
	}

	cursor, err := db.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("error executing $currentOp aggregation: %w", err)
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("error decoding results: %w", err)
	}

	return results, nil
}

func (c *Collector) aggregateByAppName(operations []bson.M) map[string]*connectionStats {
	appNameStats := make(map[string]*connectionStats)

	for _, op := range operations {
		desc := getStringValue(op, "desc")
		// Only count connections (desc starts with "conn")
		if desc == "" || !strings.HasPrefix(desc, "conn") {
			continue
		}

		// Extract appName
		appName := getStringValue(op, "appName")
		if appName == "" {
			appName = "(no appName)"
		}

		// Clean up appName for better labels
		appName = cleanAppName(appName)

		// Get or create stats for this appName
		stats, exists := appNameStats[appName]
		if !exists {
			stats = &connectionStats{}
			appNameStats[appName] = stats
		}

		stats.totalCount++

		// Extract active status
		active := false
		if activeVal, ok := op["active"].(bool); ok {
			active = activeVal
		}

		if active {
			stats.activeCount++
		} else {
			stats.inactiveCount++
		}
	}

	return appNameStats
}

func getStringValue(doc bson.M, key string) string {
	if val, ok := doc[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// cleanAppName truncates specific MongoDB application names for cleaner labels
func cleanAppName(appName string) string {
	// MongoDB Automation Agent - remove version and git info
	if strings.HasPrefix(appName, "MongoDB Automation Agent") {
		return "MongoDB Automation Agent"
	}

	// MongoDB Monitoring Module - remove version and git info
	if strings.HasPrefix(appName, "MongoDB Monitoring Module") {
		return "MongoDB Monitoring Module"
	}

	// MongoDB Compass - remove UUID suffixes
	if strings.HasPrefix(appName, "MongoDB Compass--") {
		return "MongoDB Compass"
	}

	return appName
}

func main() {
	flag.Parse()

	if *mongoURI == "" {
		log.Fatal("MongoDB URI is required (use -mongodb.uri flag)")
	}

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(*mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Error connecting to MongoDB: %v", err)
	}
	defer client.Disconnect(context.Background())

	// Test connection
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Error pinging MongoDB: %v", err)
	}

	log.Printf("Successfully connected to MongoDB")

	// Create and register collector
	collector := NewCollector(client)
	prometheus.MustRegister(collector)

	// Set up HTTP server
	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>
<head><title>MongoDB Connections Exporter</title></head>
<body>
<h1>MongoDB Connections Exporter</h1>
<p><a href='/metrics'>Metrics</a></p>
</body>
</html>`))
	})

	log.Printf("Starting exporter on %s", *listenAddress)
	if err := http.ListenAndServe(*listenAddress, nil); err != nil {
		log.Fatalf("Error starting HTTP server: %v", err)
	}
}
