#!/bin/sh
set -e

echo "🎯 Starting Lab Agent Server..."

# Ensure server-logs directory exists
mkdir -p ./server-logs

# Environment variables
SERVER_PORT=${SERVER_PORT:-"8443"}

echo "🚀 Starting lab agent server on port $SERVER_PORT..."

# Start agent server
exec ./agent_server