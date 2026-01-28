#!/bin/bash

# Script to setup and start PostgreSQL database for Agora Server
# This script starts PostgreSQL service and creates the necessary database and user

set -e

echo "Starting PostgreSQL service..."
service postgresql start

echo "Checking PostgreSQL status..."
service postgresql status

echo "Creating database user 'agora_user'..."
sudo -u postgres psql -c "CREATE USER agora_user WITH PASSWORD 'agora_password';" 2>/dev/null || echo "User already exists"

echo "Creating database 'agora_db'..."
sudo -u postgres psql -c "CREATE DATABASE agora_db OWNER agora_user;" 2>/dev/null || echo "Database already exists"

echo "Granting privileges..."
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE agora_db TO agora_user;"

echo "PostgreSQL setup complete!"
echo "Database: agora_db"
echo "User: agora_user"
echo "Host: localhost"
echo "Port: 5432"