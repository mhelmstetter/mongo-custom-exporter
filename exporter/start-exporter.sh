#!/bin/bash

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Load environment variables from .env file
if [ -f "$SCRIPT_DIR/.env" ]; then
  export $(cat "$SCRIPT_DIR/.env" | grep -v '^#' | xargs)
fi

# Start the exporter
exec "$SCRIPT_DIR/mongo-custom-exporter" \
  -mongodb.uri="$MONGODB_URI" \
  -web.listen-address=":9218"
