#!/bin/bash

# Test polling script for omikuji reservation system
# Creates a reservation and polls its status every 2 seconds

API_BASE="http://localhost:8080/api"
USER_INPUT="今年の運勢はどうでしょうか？"

echo "=== Creating reservation ==="
RESPONSE=$(curl -s -X POST "${API_BASE}/reservation" \
  -H "Content-Type: application/json" \
  -d "{\"user_input\": \"${USER_INPUT}\"}")

echo "Response: ${RESPONSE}"

UUID=$(echo "${RESPONSE}" | grep -o '"uuid":"[^"]*' | cut -d'"' -f4)

if [ -z "${UUID}" ]; then
  echo "Failed to extract UUID from response"
  exit 1
fi

echo "UUID: ${UUID}"
echo ""
echo "=== Polling status every 2 seconds ==="

COUNTER=1
while true; do
  echo "--- Poll #${COUNTER} ($(date +%H:%M:%S)) ---"

  RESPONSE=$(curl -s "${API_BASE}/reservation/${UUID}")
  echo "Raw response: ${RESPONSE}"

  # Try to format with jq if available and valid JSON
  if command -v jq &> /dev/null; then
    echo "${RESPONSE}" | jq '.' 2>/dev/null || echo "(jq formatting failed, showing raw response above)"
  fi

  STATUS=$(echo "${RESPONSE}" | grep -o '"status":"[^"]*' | cut -d'"' -f4)

  if [ "${STATUS}" = "completed" ] || [ "${STATUS}" = "error" ]; then
    echo ""
    echo "=== Final status reached: ${STATUS} ==="
    break
  fi

  echo ""
  sleep 2
  COUNTER=$((COUNTER + 1))
done
