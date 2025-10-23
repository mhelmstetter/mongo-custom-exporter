#!/bin/bash

# Load environment variables from .env file
if [ -f "/Users/mh/git/mongo-connections-analyzer/exporter/.env" ]; then
  export $(cat /Users/mh/git/mongo-connections-analyzer/exporter/.env | grep -v '^#' | xargs)
fi

# Start the exporter
exec /Users/mh/git/mongo-connections-analyzer/exporter/mongodb-connections-exporter \
  -mongodb.uri="$MONGODB_URI" \
  -web.listen-address=":9218"
