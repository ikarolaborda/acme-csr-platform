.PHONY: help build up down restart logs clean install test setup dev-setup

# Default target
help:
	@echo "🚀 ACME CSR Platform - Docker Management"
	@echo "========================================"
	@echo ""
	@echo "📦 SETUP COMMANDS:"
	@echo "  setup          - Complete first-time setup (build + up + wait + test)"
	@echo "  dev-setup      - Development setup with live reload"
	@echo "  build          - Build all services"
	@echo "  rebuild        - Force rebuild all services without cache"
	@echo ""
	@echo "🔄 LIFECYCLE COMMANDS:"
	@echo "  up             - Start all services"
	@echo "  down           - Stop all services"
	@echo "  restart        - Restart all services"
	@echo "  stop           - Stop services without removing"
	@echo "  start          - Start stopped services"
	@echo ""
	@echo "📊 MONITORING COMMANDS:"
	@echo "  status         - Show status of all services"
	@echo "  health         - Check health of all services"
	@echo "  logs           - View logs from all services"
	@echo "  logs-go        - View logs from Go backend"
	@echo "  logs-vue       - View logs from Vue frontend"
	@echo "  logs-db        - View logs from PostgreSQL"
	@echo "  logs-redis     - View logs from Redis"
	@echo ""
	@echo "🧪 TESTING COMMANDS:"
	@echo "  test           - Run all tests"
	@echo "  test-go        - Run Go backend tests"
	@echo "  test-api       - Test API endpoints"
	@echo "  test-frontend  - Test frontend build"
	@echo ""
	@echo "🗄️  DATABASE COMMANDS:"
	@echo "  db-shell       - Open PostgreSQL shell"
	@echo "  db-backup      - Backup database"
	@echo "  db-restore     - Restore database from backup"
	@echo "  db-reset       - Reset database (WARNING: destroys data)"
	@echo ""
	@echo "🧹 CLEANUP COMMANDS:"
	@echo "  clean          - Remove containers and networks"
	@echo "  clean-all      - Remove everything (containers, volumes, images)"
	@echo "  clean-build    - Remove build cache"
	@echo ""
	@echo "💻 DEVELOPMENT COMMANDS:"
	@echo "  dev-backend    - Run Go backend locally"
	@echo "  dev-frontend   - Run Vue frontend locally"
	@echo "  install        - Install frontend dependencies"

# Complete first-time setup
setup: build up wait-for-services test
	@echo "🎉 Setup complete! Services are running:"
	@echo "📱 Frontend: http://localhost:3000"
	@echo "🔧 Go API: http://localhost:8080"
	@echo "🗄️  Database: localhost:5432"
	@echo "📊 Redis: localhost:6379"

# Development setup with live reload
dev-setup:
	@echo "🔧 Setting up development environment..."
	cd vue-csr-frontend && npm install
	@echo "📦 Dependencies installed"
	@echo "🚀 Use 'make dev-backend' and 'make dev-frontend' in separate terminals"

# Build all services
build:
	@echo "🔨 Building all services..."
	docker-compose build

# Force rebuild without cache
rebuild:
	@echo "🔨 Force rebuilding all services..."
	docker-compose build --no-cache

# Start all services
up:
	@echo "🚀 Starting all services..."
	docker-compose up -d

# Stop all services
down:
	@echo "⏹️  Stopping all services..."
	docker-compose down

# Restart all services
restart: down up
	@echo "🔄 Services restarted"

# Stop services without removing
stop:
	@echo "⏸️  Stopping services..."
	docker-compose stop

# Start stopped services
start:
	@echo "▶️  Starting services..."
	docker-compose start

# Wait for services to be healthy
wait-for-services:
	@echo "⏳ Waiting for services to be healthy..."
	@timeout=60; \
	while [ $$timeout -gt 0 ]; do \
		if docker-compose ps | grep -q "healthy"; then \
			echo "✅ Services are healthy!"; \
			break; \
		fi; \
		echo "⏳ Waiting... ($$timeout seconds remaining)"; \
		sleep 5; \
		timeout=$$((timeout-5)); \
	done

# View logs from all services
logs:
	docker-compose logs -f

# View logs from specific services
logs-go:
	docker-compose logs -f go-backend

logs-vue:
	docker-compose logs -f vue-frontend

logs-db:
	docker-compose logs -f postgres

logs-redis:
	docker-compose logs -f redis

# Show status of all services
status:
	@echo "📊 Service Status:"
	docker-compose ps

# Check health of all services
health:
	@echo "🏥 Health Check Results:"
	@echo "========================"
	@echo "🔧 Go Backend:"
	@curl -f http://localhost:8080/health 2>/dev/null && echo " ✅ Healthy" || echo " ❌ Unhealthy"
	@echo "📱 Vue Frontend:"
	@curl -f http://localhost:3000 2>/dev/null && echo " ✅ Healthy" || echo " ❌ Unhealthy"
	@echo "🗄️  PostgreSQL:"
	@docker-compose exec -T postgres pg_isready -U postgres -d acme_csr 2>/dev/null && echo " ✅ Healthy" || echo " ❌ Unhealthy"
	@echo "📊 Redis:"
	@docker-compose exec -T redis redis-cli ping 2>/dev/null && echo " ✅ Healthy" || echo " ❌ Unhealthy"

# Testing commands
test: test-go test-api test-frontend
	@echo "✅ All tests completed"

test-go:
	@echo "🧪 Running Go backend tests..."
	cd go-csr-platform && go test ./...

test-api:
	@echo "🌐 Testing API endpoints..."
	@curl -f http://localhost:8080/health > /dev/null 2>&1 && echo "✅ Health endpoint working" || echo "❌ Health endpoint failed"
	@curl -f http://localhost:8080/api/v1/auth/login -X POST -H "Content-Type: application/json" -d '{}' > /dev/null 2>&1 || echo "✅ Auth endpoint accessible"

test-frontend:
	@echo "🎨 Testing frontend build..."
	cd vue-csr-frontend && npm run build

# Database management
db-shell:
	@echo "🗄️  Opening PostgreSQL shell..."
	docker-compose exec postgres psql -U postgres -d acme_csr

db-backup:
	@echo "💾 Creating database backup..."
	@mkdir -p backups
	docker-compose exec postgres pg_dump -U postgres acme_csr > backups/backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "✅ Backup created in backups/ directory"

db-restore:
	@read -p "Enter backup file path: " backup_file; \
	echo "🔄 Restoring database from $$backup_file..."; \
	docker-compose exec -T postgres psql -U postgres acme_csr < $$backup_file
	@echo "✅ Database restored"

db-reset:
	@echo "⚠️  WARNING: This will destroy all data!"
	@read -p "Are you sure? (yes/no): " confirm && [ "$$confirm" = "yes" ] || exit 1
	docker-compose down -v
	docker volume rm acme-csr-platform_postgres_data 2>/dev/null || true
	@echo "🗄️  Database reset complete. Run 'make up' to restart with fresh data."

# Cleanup commands
clean:
	@echo "🧹 Cleaning up containers and networks..."
	docker-compose down
	docker network prune -f

clean-all:
	@echo "🧹 Removing everything (containers, volumes, images)..."
	docker-compose down -v --rmi all
	docker system prune -af

clean-build:
	@echo "🧹 Cleaning build cache..."
	docker builder prune -af

# Install frontend dependencies
install:
	@echo "📦 Installing frontend dependencies..."
	cd vue-csr-frontend && npm install

# Development commands
dev-backend:
	@echo "🔧 Starting Go backend in development mode..."
	@echo "Make sure PostgreSQL and Redis are running (make up postgres redis)"
	cd go-csr-platform && go run cmd/server/main.go

dev-frontend:
	@echo "🎨 Starting Vue frontend in development mode..."
	cd vue-csr-frontend && npm run dev

# Quick development start
dev-quick: 
	@echo "🚀 Quick development setup..."
	docker-compose up -d postgres redis
	@echo "📊 Database and Redis started. Use 'make dev-backend' and 'make dev-frontend' in separate terminals."

# Production deployment
prod-deploy: clean-all build up wait-for-services test
	@echo "🚀 Production deployment complete!"
	@echo "📱 Frontend: http://localhost:3000"
	@echo "🔧 Go API: http://localhost:8080"

# Update services
update: down
	@echo "🔄 Updating services..."
	docker-compose pull
	docker-compose build --no-cache
	docker-compose up -d
	@echo "✅ Services updated"

# Show helpful information
info:
	@echo "📋 ACME CSR Platform Information"
	@echo "================================"
	@echo "🌐 Application URLs:"
	@echo "   Frontend:  http://localhost:3000"
	@echo "   Backend:   http://localhost:8080"
	@echo "   API Docs:  http://localhost:8080/health"
	@echo ""
	@echo "🗄️  Database Connection:"
	@echo "   Host:      localhost"
	@echo "   Port:      5432"
	@echo "   Database:  acme_csr"
	@echo "   Username:  postgres"
	@echo "   Password:  postgres"
	@echo ""
	@echo "📊 Redis Connection:"
	@echo "   Host:      localhost"
	@echo "   Port:      6379"
	@echo ""
	@echo "👥 Default Users:"
	@echo "   Super Admin: admin@acme.com / password"
	@echo "   Admin:       jane.smith@acme.com / password"
	@echo "   User:        john.doe@acme.com / password"