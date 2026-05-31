#!/bin/bash

echo "=== Go RBAC API - Quick Start (No Docker) ==="
echo ""

# Check Go
echo "✓ Checking Go installation..."
go version || { echo "✗ Go not installed"; exit 1; }

# Check MySQL
echo "✓ Checking MySQL installation..."
mysql --version || { echo "✗ MySQL not installed"; exit 1; }

# Copy .env
if [ ! -f ".env" ]; then
    echo "✓ Creating .env from template..."
    cp .env.example .env
    echo "  ⚠ Edit .env with your MySQL credentials"
fi

# Download dependencies
echo "✓ Downloading Go dependencies..."
go mod download
go mod tidy

echo ""
echo "=== Setup Complete! ==="
echo ""
echo "Next steps:"
echo "1. Edit .env with your MySQL connection details"
echo "2. Ensure MySQL is running"
echo "3. Run: go run ./cmd/api/main.go"
echo ""
echo "Default credentials:"
echo "  Email: admin@example.com"
echo "  Password: admin123"
