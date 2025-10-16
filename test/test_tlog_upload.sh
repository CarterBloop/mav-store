#!/usr/bin/env bash
set -euo pipefail

BASE_URL="http://localhost:8080"

# create vehicle
echo "Creating vehicle..."
VEHICLE_JSON=$(curl -s -X POST "$BASE_URL/vehicles" \
  -H "Content-Type: application/json" \
  -d '{"name":"TestVehicle","model":"Quadcopter","firmware":"Ardupilot"}')

VEHICLE_ID=$(echo "$VEHICLE_JSON" | jq -r '.id')
echo "Vehicle created: $VEHICLE_ID"

# create session
echo "Creating session for vehicle $VEHICLE_ID..."
SESSION_JSON=$(curl -s -X POST "$BASE_URL/vehicles/$VEHICLE_ID/sessions" \
  -H "Content-Type: application/json" \
  -d '{"source":"test-upload"}')

SESSION_ID=$(echo "$SESSION_JSON" | jq -r '.id')
echo "Session created: $SESSION_ID"

# upload .tlog file
TLOG_FILE="${1:-vtol_example.tlog}"
if [ ! -f "$TLOG_FILE" ]; then
  echo "ERROR: TLOG file '$TLOG_FILE' not found"
  exit 1
fi

echo "Uploading tlog $TLOG_FILE to session $SESSION_ID..."
UPLOAD_JSON=$(curl -s -X POST "$BASE_URL/sessions/$SESSION_ID/tlog" \
  -F "file=@$TLOG_FILE")

MESSAGES=$(echo "$UPLOAD_JSON" | jq -r '.messages')
STATUS=$(echo "$UPLOAD_JSON" | jq -r '.status')
echo "Upload status: $STATUS, messages ingested: $MESSAGES"

# fetch telemetry
echo "Fetching first 5 telemetry messages..."
curl -s "$BASE_URL/sessions/$SESSION_ID/telemetry?limit=5" | jq .