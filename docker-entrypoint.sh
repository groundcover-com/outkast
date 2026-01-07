#!/bin/sh
set -e

echo "Starting Outkast services..."

# Start the scraper in the background
echo "Starting scraper service..."
/app/scraper &

# Start the API server in the foreground
echo "Starting API server on port ${PORT:-9090}..."
exec /app/api
