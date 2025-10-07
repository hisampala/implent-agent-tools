#!/bin/sh
set -e

echo "🚀 Starting Lab Implant..."

# Ensure lab_reports directory exists
mkdir -p ./lab_reports

# Check environment variables
LAB_SERVER=${LAB_SERVER:-"lab-agent:8443"}

echo "📋 Implant Configuration:"
echo "   Local Output Dir: ./lab_reports"
echo "   Lab Server: $LAB_SERVER"
echo ""

# Start implant
exec ./implant_lab --lab-send