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
	mongoURI      = flag.String("mongodb.uri", "", "MongoDB connection URI")
	listenAddress = flag.String("web.listen-address", ":9218", "Address to listen on for web interface and telemetry")
)

// Collector implements the Prometheus Collector interface
type Collector struct {
	client *mongo.Client

	totalConnections    *prometheus.Desc
	activeConnections   *prometheus.Desc
	inactiveConnections *prometheus.Desc

	totalConnectionsByUser    *prometheus.Desc
	activeConnectionsByUser   *prometheus.Desc
	inactiveConnectionsByUser *prometheus.Desc

	totalConnectionsByDriver    *prometheus.Desc
	activeConnectionsByDriver   *prometheus.Desc
	inactiveConnectionsByDriver *prometheus.Desc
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
		totalConnectionsByUser: prometheus.NewDesc(
			"mongodb_connections_by_user_total",
			"Total number of connections by user",
			[]string{"user"},
			nil,
		),
		activeConnectionsByUser: prometheus.NewDesc(
			"mongodb_connections_by_user_active",
			"Number of active connections by user",
			[]string{"user"},
			nil,
		),
		inactiveConnectionsByUser: prometheus.NewDesc(
			"mongodb_connections_by_user_inactive",
			"Number of inactive connections by user",
			[]string{"user"},
			nil,
		),
		totalConnectionsByDriver: prometheus.NewDesc(
			"mongodb_connections_by_driver_total",
			"Total number of connections by driver",
			[]string{"driver_name", "driver_version"},
			nil,
		),
		activeConnectionsByDriver: prometheus.NewDesc(
			"mongodb_connections_by_driver_active",
			"Number of active connections by driver",
			[]string{"driver_name", "driver_version"},
			nil,
		),
		inactiveConnectionsByDriver: prometheus.NewDesc(
			"mongodb_connections_by_driver_inactive",
			"Number of inactive connections by driver",
			[]string{"driver_name", "driver_version"},
			nil,
		),
	}
}

// Describe implements the Prometheus Collector interface
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.totalConnections
	ch <- c.activeConnections
	ch <- c.inactiveConnections
	ch <- c.totalConnectionsByUser
	ch <- c.activeConnectionsByUser
	ch <- c.inactiveConnectionsByUser
	ch <- c.totalConnectionsByDriver
	ch <- c.activeConnectionsByDriver
	ch <- c.inactiveConnectionsByDriver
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

	// Aggregate by appName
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

	// Aggregate by user
	userStats := c.aggregateByUser(operations)
	for user, s := range userStats {
		ch <- prometheus.MustNewConstMetric(
			c.totalConnectionsByUser,
			prometheus.GaugeValue,
			float64(s.totalCount),
			user,
		)
		ch <- prometheus.MustNewConstMetric(
			c.activeConnectionsByUser,
			prometheus.GaugeValue,
			float64(s.activeCount),
			user,
		)
		ch <- prometheus.MustNewConstMetric(
			c.inactiveConnectionsByUser,
			prometheus.GaugeValue,
			float64(s.inactiveCount),
			user,
		)
	}

	// Aggregate by driver
	driverStats := c.aggregateByDriver(operations)
	for driver, s := range driverStats {
		ch <- prometheus.MustNewConstMetric(
			c.totalConnectionsByDriver,
			prometheus.GaugeValue,
			float64(s.totalCount),
			driver.name,
			driver.version,
		)
		ch <- prometheus.MustNewConstMetric(
			c.activeConnectionsByDriver,
			prometheus.GaugeValue,
			float64(s.activeCount),
			driver.name,
			driver.version,
		)
		ch <- prometheus.MustNewConstMetric(
			c.inactiveConnectionsByDriver,
			prometheus.GaugeValue,
			float64(s.inactiveCount),
			driver.name,
			driver.version,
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

func (c *Collector) aggregateByUser(operations []bson.M) map[string]*connectionStats {
	userStats := make(map[string]*connectionStats)

	for _, op := range operations {
		desc := getStringValue(op, "desc")
		// Only count connections (desc starts with "conn")
		if desc == "" || !strings.HasPrefix(desc, "conn") {
			continue
		}

		// Extract user from effectiveUsers array
		user := "(no user)"

		// effectiveUsers can be either primitive.A or []interface{}
		var effectiveUsers []interface{}
		switch v := op["effectiveUsers"].(type) {
		case bson.A:
			effectiveUsers = v
		case []interface{}:
			effectiveUsers = v
		}

		if len(effectiveUsers) > 0 {
			if userObj, ok := effectiveUsers[0].(bson.M); ok {
				if userVal := getStringValue(userObj, "user"); userVal != "" {
					user = userVal
				}
			}
		}

		// Fallback: try "user" field directly
		if user == "(no user)" {
			if userVal := getStringValue(op, "user"); userVal != "" {
				user = userVal
			}
		}

		// Get or create stats for this user
		stats, exists := userStats[user]
		if !exists {
			stats = &connectionStats{}
			userStats[user] = stats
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

	return userStats
}

type driverKey struct {
	name    string
	version string
}

func (c *Collector) aggregateByDriver(operations []bson.M) map[driverKey]*connectionStats {
	driverStats := make(map[driverKey]*connectionStats)

	for _, op := range operations {
		desc := getStringValue(op, "desc")
		// Only count connections (desc starts with "conn")
		if desc == "" || !strings.HasPrefix(desc, "conn") {
			continue
		}

		// Extract driver info from clientMetadata
		driverName := "(no driver)"
		driverVersion := "(no version)"

		if clientMetadata, ok := op["clientMetadata"].(bson.M); ok {
			if driver, ok := clientMetadata["driver"].(bson.M); ok {
				if name := getStringValue(driver, "name"); name != "" {
					driverName = name
				}
				if version := getStringValue(driver, "version"); version != "" {
					driverVersion = version
				}
			}
		}

		key := driverKey{name: driverName, version: driverVersion}

		// Get or create stats for this driver
		stats, exists := driverStats[key]
		if !exists {
			stats = &connectionStats{}
			driverStats[key] = stats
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

	return driverStats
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
