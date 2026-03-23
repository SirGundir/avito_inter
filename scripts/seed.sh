#!/bin/bash
set -e

echo "Seeding database with test data..."

# Wait for API to be ready
echo "Waiting for API to be ready..."
until curl -s http://localhost:8080/_info > /dev/null 2>&1; do
    echo "  Waiting..."
    sleep 2
done
echo "API is ready"

# Get admin token
echo "Getting admin token..."
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}' | jq -r '.token')

if [ -z "$ADMIN_TOKEN" ] || [ "$ADMIN_TOKEN" == "null" ]; then
    echo "Failed to get admin token"
    exit 1
fi
echo "Got admin token"

# Create rooms
echo ""
echo "Creating rooms..."

ROOM1=$(curl -s -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Conference Room A", "description": "Large conference room with projector", "capacity": 20}' \
  | jq -r '.room.id')
echo "  Created room: Conference Room A ($ROOM1)"

ROOM2=$(curl -s -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Meeting Room B", "description": "Small meeting room", "capacity": 6}' \
  | jq -r '.room.id')
echo " Created room: Meeting Room B ($ROOM2)"

ROOM3=$(curl -s -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Brainstorm Space", "description": "Creative space with whiteboard", "capacity": 8}' \
  | jq -r '.room.id')
echo "  Created room: Brainstorm Space ($ROOM3)"

# Create schedules
echo ""
echo "Creating schedules..."

# Room 1: Mon-Fri, 9:00-18:00
curl -s -X POST http://localhost:8080/schedules/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"roomId\": \"$ROOM1\", \"daysOfWeek\": [1,2,3,4,5], \"startTime\": \"09:00\", \"endTime\": \"18:00\"}" > /dev/null
echo "Created schedule for Conference Room A (Mon-Fri, 9:00-18:00)"

# Room 2: Mon-Fri, 10:00-17:00
curl -s -X POST http://localhost:8080/schedules/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"roomId\": \"$ROOM2\", \"daysOfWeek\": [1,2,3,4,5], \"startTime\": \"10:00\", \"endTime\": \"17:00\"}" > /dev/null
echo " Created schedule for Meeting Room B (Mon-Fri, 10:00-17:00)"

# Room 3: Mon-Thu, 13:00-20:00
curl -s -X POST http://localhost:8080/schedules/create \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"roomId\": \"$ROOM3\", \"daysOfWeek\": [1,2,3,4], \"startTime\": \"13:00\", \"endTime\": \"20:00\"}" > /dev/null
echo "Created schedule for Brainstorm Space (Mon-Thu, 13:00-20:00)"

echo "Database seeded successfully!"
echo "Summary:"
echo "  - 3 rooms created"
echo "  - 3 schedules created"
echo "  - Slots generated for next 7 days"
echo "Test credentials:"
echo "  Admin: Use /dummyLogin with role 'admin'"
echo "  User:  Use /dummyLogin with role 'user'"
