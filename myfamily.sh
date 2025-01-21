#!/bin/bash

# Check if HERO_ID is set
if [ -z "$HERO_ID" ]; then
  echo "HERO_ID is not set. Please set it using 'export HERO_ID=<id>'."
  exit 1
fi

# Fetch the JSON data
JSON_URL="https://01.tomorrow-school.ai/assets/superhero/all.json"
DATA=$(curl -s "$JSON_URL")

# Extract the superhero's relatives
RELATIVES=$(echo "$DATA" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .connections.relatives')

# Check if relatives were found
if [ -z "$RELATIVES" ]; then
  echo "No relatives found for HERO_ID=$HERO_ID."
else
  echo "$RELATIVES"
fi