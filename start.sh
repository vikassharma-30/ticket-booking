#!/bin/bash

echo "🎬 Starting Movie Ticket Booking System..."
echo ""
echo "Building application..."
go build -o ./build/ticket-booking ./cmd/api/main.go

if [ $? -eq 0 ]; then
    echo "Build successful!"
    echo ""
    echo "Starting server on http://localhost:8080"
    echo ""
    ./build/ticket-booking
else
    echo "Build failed!"
    exit 1
fi
