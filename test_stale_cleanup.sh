#!/bin/bash

# Test script for stale reservation cleanup functionality
# This script verifies that reservations not polled for 10+ seconds are automatically deleted

set -e

BASE_URL="http://localhost:8080"
DB_PATH="db/dev/omikuji.db"

echo "=== Stale Reservation Cleanup Test ==="
echo ""

# Start the server in background
echo "1. Starting server..."
go run . &
SERVER_PID=$!
sleep 2
echo "   Server started (PID: $SERVER_PID)"
echo ""

# Cleanup function
cleanup() {
    echo ""
    echo "Cleaning up..."
    kill $SERVER_PID 2>/dev/null || true
    wait $SERVER_PID 2>/dev/null || true
    echo "Server stopped"
}
trap cleanup EXIT

# Test 1: Create a reservation and verify it's in the database
echo "2. Creating reservation #1..."
RESPONSE1=$(curl -s -X POST "$BASE_URL/api/reservation" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "Test reservation 1"}')
UUID1=$(echo $RESPONSE1 | grep -o '"uuid":"[^"]*"' | cut -d'"' -f4)
echo "   Created: $UUID1"
echo "   Response: $RESPONSE1"
echo ""

# Check database
echo "3. Checking database - should have 1 reservation with status='waiting'..."
COUNT=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations WHERE status='waiting';")
echo "   Waiting reservations: $COUNT"
sqlite3 $DB_PATH "SELECT uuid, status, created_at, last_get_at FROM reservations WHERE uuid='$UUID1';" -header
echo ""

# Test 2: GET immediately (should update last_get_at and NOT be deleted)
echo "4. GET reservation #1 immediately (should succeed)..."
RESPONSE2=$(curl -s "$BASE_URL/api/reservation/$UUID1")
echo "   Response: $RESPONSE2"
echo ""

# Check last_get_at was updated
echo "5. Checking database - last_get_at should be set now..."
sqlite3 $DB_PATH "SELECT uuid, status, created_at, last_get_at FROM reservations WHERE uuid='$UUID1';" -header
echo ""

# Test 3: Create another reservation and don't poll it
echo "6. Creating reservation #2 (will NOT poll it)..."
RESPONSE3=$(curl -s -X POST "$BASE_URL/api/reservation" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "Test reservation 2 - will be stale"}')
UUID2=$(echo $RESPONSE3 | grep -o '"uuid":"[^"]*"' | cut -d'"' -f4)
echo "   Created: $UUID2"
echo "   Response: $RESPONSE3"
echo ""

# Check database
echo "7. Checking database - should have 2 waiting reservations..."
COUNT=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations WHERE status='waiting';")
echo "   Waiting reservations: $COUNT"
sqlite3 $DB_PATH "SELECT uuid, status, created_at, last_get_at FROM reservations WHERE status='waiting';" -header
echo ""

# Test 4: Wait 11 seconds
echo "8. Waiting 11 seconds for reservation #2 to become stale..."
for i in {11..1}; do
    echo -n "   $i..."
    sleep 1
done
echo " done!"
echo ""

# Test 5: Poll reservation #1 again (this should trigger cleanup of #2)
echo "9. GET reservation #1 again (should trigger cleanup of stale #2)..."
RESPONSE4=$(curl -s "$BASE_URL/api/reservation/$UUID1")
echo "   Response: $RESPONSE4"
echo ""

# Check database - reservation #2 should be deleted
echo "10. Checking database - reservation #2 should be DELETED..."
COUNT=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations WHERE status='waiting';")
echo "   Waiting reservations: $COUNT"
echo ""
echo "   All waiting reservations:"
sqlite3 $DB_PATH "SELECT uuid, status, created_at, last_get_at FROM reservations WHERE status='waiting';" -header
echo ""

# Verify reservation #2 is gone
EXISTS=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations WHERE uuid='$UUID2';")
if [ "$EXISTS" -eq "0" ]; then
    echo "   ✓ SUCCESS: Reservation #2 was deleted (stale cleanup worked!)"
else
    echo "   ✗ FAIL: Reservation #2 still exists"
    sqlite3 $DB_PATH "SELECT uuid, status, created_at, last_get_at FROM reservations WHERE uuid='$UUID2';" -header
fi
echo ""

# Test 6: Try to GET the deleted reservation #2 (should return 404)
echo "11. GET reservation #2 (should return 404 Not Found)..."
HTTP_CODE=$(curl -s -o /tmp/response.json -w "%{http_code}" "$BASE_URL/api/reservation/$UUID2")
RESPONSE5=$(cat /tmp/response.json)
echo "   HTTP Status: $HTTP_CODE"
echo "   Response: $RESPONSE5"
if [ "$HTTP_CODE" -eq "404" ]; then
    echo "   ✓ SUCCESS: Got 404 as expected"
else
    echo "   ✗ FAIL: Expected 404, got $HTTP_CODE"
fi
echo ""

# Test 7: Create reservation #3, wait 12 seconds, then try to GET it (should be auto-deleted)
echo "12. Creating reservation #3 (will wait 12 seconds before first GET)..."
RESPONSE6=$(curl -s -X POST "$BASE_URL/api/reservation" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "Test reservation 3 - never polled"}')
UUID3=$(echo $RESPONSE6 | grep -o '"uuid":"[^"]*"' | cut -d'"' -f4)
echo "   Created: $UUID3"
echo ""

echo "13. Waiting 12 seconds..."
for i in {12..1}; do
    echo -n "   $i..."
    sleep 1
done
echo " done!"
echo ""

echo "14. GET reservation #3 for the FIRST time (should be deleted and return 404)..."
HTTP_CODE2=$(curl -s -o /tmp/response2.json -w "%{http_code}" "$BASE_URL/api/reservation/$UUID3")
RESPONSE7=$(cat /tmp/response2.json)
echo "   HTTP Status: $HTTP_CODE2"
echo "   Response: $RESPONSE7"
if [ "$HTTP_CODE2" -eq "404" ]; then
    echo "   ✓ SUCCESS: Got 404 as expected (reservation was auto-deleted due to never being polled)"
else
    echo "   ✗ FAIL: Expected 404, got $HTTP_CODE2"
fi
echo ""

# Final database state
echo "15. Final database state:"
echo "   All reservations:"
sqlite3 $DB_PATH "SELECT uuid, status, user_input, created_at, last_get_at FROM reservations;" -header
echo ""
COUNT_TOTAL=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations;")
COUNT_WAITING=$(sqlite3 $DB_PATH "SELECT COUNT(*) FROM reservations WHERE status='waiting';")
echo "   Total reservations: $COUNT_TOTAL"
echo "   Waiting reservations: $COUNT_WAITING"
echo ""

echo "=== Test Complete ==="
