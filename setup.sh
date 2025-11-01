#!/bin/bash

# Gorchestra Chat - Full Stack Startup Script
set -e

echo "🚀 Starting Gorchestra Chat Application..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check prerequisites
print_status "Checking prerequisites..."

if ! command -v docker &> /dev/null; then
    print_error "Docker is required but not installed."
    exit 1
fi

if ! command -v go &> /dev/null; then
    print_error "Go is required but not installed."
    exit 1
fi

if ! command -v node &> /dev/null; then
    print_error "Node.js is required but not installed."
    exit 1
fi

print_success "All prerequisites found!"

# Start infrastructure
print_status "Starting PostgreSQL and Kafka..."
docker compose up -d postgres kafka

# Wait for services to be ready
print_status "Waiting for services to be ready..."
sleep 10

# Check if services are running
if ! docker compose ps | grep -q "postgres.*Up"; then
    print_error "PostgreSQL failed to start"
    exit 1
fi

if ! docker compose ps | grep -q "kafka.*Up"; then
    print_error "Kafka failed to start"
    exit 1
fi

print_success "Infrastructure services are running!"

# Setup backend
print_status "Setting up Go backend..."
cd backend

# Install dependencies
go mod tidy

# Build backend
go build -o gorchestra-backend .

print_success "Backend built successfully!"

# Setup frontend
print_status "Setting up React frontend..."
cd ../frontend

# Install dependencies if node_modules doesn't exist
if [ ! -d "node_modules" ]; then
    print_status "Installing npm dependencies..."
    npm install
fi

print_success "Frontend setup complete!"

# Create startup commands
cat > ../start-backend.sh << 'EOF'
#!/bin/bash
cd backend
echo "🚀 Starting Go backend on http://localhost:8080"
echo "📖 Swagger docs: http://localhost:8080/swagger/index.html"
./gorchestra-backend
EOF

cat > ../start-frontend.sh << 'EOF'
#!/bin/bash
cd frontend
echo "🚀 Starting React frontend on http://localhost:3000"
npm start
EOF

chmod +x ../start-backend.sh
chmod +x ../start-frontend.sh

# Print final instructions
echo ""
print_success "🎉 Setup complete!"
echo ""
print_status "Next steps:"
echo "  1. Start the backend:  ./start-backend.sh"
echo "  2. Start the frontend: ./start-frontend.sh"
echo "  3. Open browser to:    http://localhost:3000"
echo ""
print_status "Available endpoints:"
echo "  • Frontend:     http://localhost:3000"
echo "  • Backend API:  http://localhost:8080"
echo "  • Swagger docs: http://localhost:8080/swagger/index.html"
echo "  • Health check: http://localhost:8080/health"
echo ""
print_status "Database connections:"
echo "  • PostgreSQL:   localhost:5432 (user: postgres, password: postgres, db: gorchestra)"
echo "  • Kafka:        localhost:9092"
echo ""
print_warning "Make sure both backend and frontend are running for full functionality!"
echo ""

# Ask if user wants to start services now
read -p "Do you want to start the backend now? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    print_status "Starting backend..."
    cd ../backend
    exec ./gorchestra-backend
fi

print_status "Run './start-backend.sh' and './start-frontend.sh' in separate terminals to start the application."