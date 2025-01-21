#!/bin/bash

URL="https://01.tomorrow-school.ai/assets/superhero/all.json"

# Fetch the JSON data
JSON_DATA=$(curl -s "$URL")
if [ $? -ne 0 ] || [ -z "$JSON_DATA" ]; then
  echo "Failed to fetch superhero data."
  exit 1
fi

# Extract the subject's relatives using HERO_ID
RELATIVES=$(echo "$JSON_DATA" | jq -r ".[] | select(.id == $HERO_ID) | .relatives")

# Check if relatives were found
if [ -z "$RELATIVES" ] || [ "$RELATIVES" == "null" ]; then
  echo "No relatives found for HERO_ID $HERO_ID."
  exit 1
fi

# Display the relatives
echo "$RELATIVES"
