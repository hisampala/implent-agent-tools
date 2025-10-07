.PHONY: help setup build up down logs clean

# Default target
help:
	@echo "🚀 Lab Implant & Agent Management"
	@echo "================================="
	@echo "Available commands:"
	@echo "  make setup        - Generate certificates and create directories"
	@echo "  make build        - Build Docker images"
	@echo "  make up           - Start lab with 1 implant"
	@echo "  make up-multi     - Start lab with 2 implants"
	@echo "  make down         - Stop and remove containers"
	@echo "  make logs         - Show all logs"
	@echo "  make logs-agent   - Show agent logs only"
	@echo "  make logs-implant - Show implant logs only"
	@echo "  make clean        - Clean up all data (certificates, logs, reports)"
	@echo "  make status       - Show container status"

# Setup certificates and directories
setup:
	@echo "🔧 Setting up lab environment..."
	@chmod +x setup.sh
	@./setup.sh

# Build all Docker images
build:
	@echo "🏗️  Building Docker images..."
	@docker-compose build

# Start lab with single implant
up: setup
	@echo "🚀 Starting lab environment..."
	@docker-compose up -d

# Start lab with multiple implants
up-multi: setup
	@echo "🚀 Starting lab environment with multiple implants..."
	@docker-compose --profile multi-implant up -d

# Stop containers
down:
	@echo "🛑 Stopping lab environment..."
	@docker-compose down

# Show all logs
logs:
	@docker-compose logs -f

# Show agent logs only
logs-agent:
	@docker-compose logs -f lab-agent

# Show implant logs only  
logs-implant:
	@docker-compose logs -f lab-implant

# Show container status
status:
	@echo "📊 Container Status:"
	@docker ps --filter "name=lab-" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

# Clean up everything
clean:
	@echo "🧹 Cleaning up lab environment..."
	@docker-compose down -v
	@sudo rm -rf shared-certs/* agent-logs/* implant-reports/* implant-reports-2/*
	@echo "✅ Cleanup completed"

# Rebuild and restart
restart: down build up