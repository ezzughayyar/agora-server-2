#!/bin/bash

# Test script for Agora Restaurant Management API
# This script tests all endpoints with different authentication strategies

set -e

BASE_URL="http://127.0.0.1:3000"
API_KEY="your-api-key-here"
JWT_TOKEN=""

echo "🚀 Starting API Tests..."

# Function to make requests with error handling
make_request() {
    local method=$1
    local url=$2
    local data=$3
    local auth=$4

    echo "📡 $method $BASE_URL$url"

    local headers=("-H" "Content-Type: application/json")

    if [ "$auth" = "api_key" ]; then
        headers+=("-H" "Authorization: ApiKey $API_KEY")
    elif [ "$auth" = "jwt" ]; then
        if [ -z "$JWT_TOKEN" ]; then
            echo "❌ JWT token not available"
            return 1
        fi
        headers+=("-H" "Authorization: Bearer $JWT_TOKEN")
    fi

    if [ -n "$data" ]; then
        headers+=("-d" "$data")
    fi

    # Make request and capture output
    local response
    response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X "$method" "${headers[@]}" "$BASE_URL$url")

    # Extract status code and body
    local body=$(echo "$response" | head -n -1)
    local status=$(echo "$response" | tail -n 1 | cut -d: -f2)

    # Only show response for errors or important calls
    if [ "$status" -ge 400 ] || [ "$method" = "POST" ] && [ "$url" = "/auth/login" ]; then
        echo "📥 Status: $status"
        echo "📄 Response: $body"
    else
        echo "📥 Status: $status"
    fi

    # Check for success
    if [ "$status" -ge 200 ] && [ "$status" -lt 300 ]; then
        echo "✅ Request successful"
        return 0
    else
        echo "❌ Request failed with status $status"
        return 1
    fi
}

# Function to seed menu items
seed_menu_items() {
    echo "🌱 Seeding menu items..."

    # Seed some menu items using JWT
    make_request "POST" "/menu-items" '{"name": "Margherita Pizza", "price": "15.99", "category": "main"}' "jwt" || echo "Failed to seed pizza"
    make_request "POST" "/menu-items" '{"name": "Caesar Salad", "price": "8.99", "category": "appetizer"}' "jwt" || echo "Failed to seed salad"
    make_request "POST" "/menu-items" '{"name": "Chocolate Cake", "price": "6.99", "category": "dessert"}' "jwt" || echo "Failed to seed cake"
    make_request "POST" "/menu-items" '{"name": "Coke", "price": "2.99", "category": "drink"}' "jwt" || echo "Failed to seed coke"

    echo "✅ Menu items seeded"
}

# Test health endpoints (no auth required)
echo "🏥 Testing Health Endpoints..."

# Basic health
response=$(make_request "GET" "/health")
echo "Health: $response"

# DB health
response=$(make_request "GET" "/health/db")
echo "DB Health: $response"

echo "✅ Health tests passed"

# Test login
echo "🔐 Testing Authentication..."

login_response=$(make_request "POST" "/auth/login" '{"email": "admin@agora.com", "password": "qwer1234"}')
if [ $? -eq 0 ]; then
    # Extract JWT token from JSON response
    # Simple extraction - in production use jq
    JWT_TOKEN=$(echo "$login_response" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    if [ -z "$JWT_TOKEN" ] || [ "$JWT_TOKEN" = "null" ]; then
        echo "❌ Failed to extract JWT token from response"
        echo "Response: $login_response"
        exit 1
    fi
    echo "✅ Authentication successful (token extracted)"
else
    echo "❌ Login failed"
    exit 1
fi

# Seed menu items
seed_menu_items

# Test menu endpoints with API key (read operations)
echo "📖 Testing Menu Read Operations (API Key Auth)..."

# Get all menu items
response=$(make_request "GET" "/menu-items" "" "api_key")
echo "All Menu Items: $response"

# Get menu item by ID (assuming ID 1 exists)
response=$(make_request "GET" "/menu-items/1" "" "api_key")
echo "Menu Item 1: $response"

# Get menu items by category
response=$(make_request "GET" "/menu-items/category/main" "" "api_key")
echo "Main Category: $response"

echo "✅ Read operations with API key passed"

# Test menu endpoints with JWT (write operations)
echo "✏️ Testing Menu Write Operations (JWT Auth)..."

# Create a new menu item
response=$(make_request "POST" "/menu-items" '{"name": "Test Burger", "price": "12.99", "category": "main"}' "jwt")
echo "Created Menu Item: $response"

# Extract the ID of the created item (simplified)
ITEM_ID=$(echo $response | grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "Created Item ID: $ITEM_ID"

# Update the menu item
response=$(make_request "PUT" "/menu-items/$ITEM_ID" '{"name": "Updated Burger", "price": "13.99", "category": "main"}' "jwt")
echo "Updated Menu Item: $response"

# Delete the menu item
response=$(make_request "DELETE" "/menu-items/$ITEM_ID" "" "jwt")
echo "Deleted Menu Item: $response"

# Get deleted items
response=$(make_request "GET" "/menu-items/deleted" "" "jwt")
echo "Deleted Items: $response"

# Restore the item
response=$(make_request "POST" "/menu-items/$ITEM_ID/restore" "" "jwt")
echo "Restored Menu Item: $response"

echo "✅ Write operations with JWT passed"

# Test user endpoints
echo "👤 Testing User Endpoints..."

# Get profile
response=$(make_request "GET" "/auth/profile" "" "jwt")
echo "User Profile: $response"

# Logout
response=$(make_request "POST" "/auth/logout")
echo "Logout: $response"

echo "✅ User endpoints passed"

# Test unauthorized access
echo "🚫 Testing Unauthorized Access..."

# Try to access protected endpoint without auth
response=$(curl -s -X GET "$BASE_URL/menu-items" -H "Content-Type: application/json")
if echo "$response" | grep -q "Unauthorized"; then
    echo "✅ Unauthorized access properly blocked"
else
    echo "❌ Unauthorized access not blocked: $response"
fi

echo "🎉 All API tests completed successfully!"