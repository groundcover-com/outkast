#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

echo -e "${BLUE}🚀 Starting Outkast development environment...${NC}"

# Ensure data directory exists
mkdir -p "$PROJECT_ROOT/data"

# Environment variables
export DATABASE_PATH="$PROJECT_ROOT/data/outkast.db"
export PORT=9090
export LOG_LEVEL=debug
export SCRAPER_INTERVAL=300

echo -e "${GREEN}📁 Database: $DATABASE_PATH${NC}"

# Cleanup function
cleanup() {
    echo -e "\n${YELLOW}🛑 Shutting down...${NC}"
    
    # Kill all background processes
    if [ -n "$API_PID" ]; then
        kill $API_PID 2>/dev/null || true
    fi
    if [ -n "$SCRAPER_PID" ]; then
        kill $SCRAPER_PID 2>/dev/null || true
    fi
    if [ -n "$FRONTEND_PID" ]; then
        kill $FRONTEND_PID 2>/dev/null || true
    fi
    
    # Kill any remaining child processes
    jobs -p | xargs -r kill 2>/dev/null || true
    
    echo -e "${GREEN}✅ Cleanup complete${NC}"
    exit 0
}

trap cleanup SIGINT SIGTERM EXIT

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed${NC}"
    exit 1
fi

# Check if Node is installed
if ! command -v node &> /dev/null; then
    echo -e "${RED}❌ Node.js is not installed${NC}"
    exit 1
fi

# Install frontend dependencies if needed
if [ ! -d "$PROJECT_ROOT/frontend/node_modules" ]; then
    echo -e "${YELLOW}📦 Installing frontend dependencies...${NC}"
    cd "$PROJECT_ROOT/frontend"
    npm install
fi

# Ensure artifacts directory exists
mkdir -p "$PROJECT_ROOT/artifacts"

# Build and run backend API
echo -e "${BLUE}🔧 Building backend API...${NC}"
cd "$PROJECT_ROOT/backend"
go build -o "$PROJECT_ROOT/artifacts/api" ./cmd/api/main.go

echo -e "${GREEN}▶️  Starting API server on port $PORT...${NC}"
"$PROJECT_ROOT/artifacts/api" &
API_PID=$!

# Build and run scraper
echo -e "${BLUE}🔧 Building scraper...${NC}"
go build -o "$PROJECT_ROOT/artifacts/scraper" ./cmd/scraper/main.go

echo -e "${GREEN}▶️  Starting scraper service...${NC}"
"$PROJECT_ROOT/artifacts/scraper" &
SCRAPER_PID=$!

# Start frontend dev server with hot reload
echo -e "${GREEN}▶️  Starting frontend dev server with hot reload...${NC}"
cd "$PROJECT_ROOT/frontend"
npm run dev &
FRONTEND_PID=$!

echo ""
echo -e "${GREEN}═══════════════════════════════════════════════${NC}"
echo -e "${GREEN}   Outkast Dev Environment Running${NC}"
echo -e "${GREEN}═══════════════════════════════════════════════${NC}"
echo -e "${BLUE}   API:      ${NC}http://localhost:9090"
echo -e "${BLUE}   Frontend: ${NC}http://localhost:3000 (hot reload)"
echo -e "${BLUE}   Database: ${NC}$DATABASE_PATH"
echo -e "${GREEN}═══════════════════════════════════════════════${NC}"
echo ""
echo -e "${YELLOW}Press Ctrl+C to stop all services${NC}"
echo ""

# Wait for all background processes
wait
