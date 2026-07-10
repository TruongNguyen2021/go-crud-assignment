#!/bin/bash

# List Products
curl -X GET http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json"

# Get Product Detail
curl -X GET http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json"

# Create Product
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
  "name": "Mechanical Keyboard",
  "description": "Wireless mechanical keyboard",
  "price": 120.50,
  "quantity": 10
}'

# Update Product
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
  "name": "Updated Keyboard",
  "description": "Updated product description",
  "price": 135.00,
  "quantity": 15
}'

# Delete Product
curl -X DELETE http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json"
