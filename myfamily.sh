#!/bin/bash

# URL containing the superhero data
URL="https://01.tomorrow-school.ai/assets/superhero/all.json"

# Check if HERO_ID is set
if [[ -z "$HERO_ID" ]]; then
  echo "Error: HERO_ID is not set. Please set it and try again."
  exit 1
fi

# Fetch the JSON data using curl
response=$(curl -s -w "%{http_code}" -o temp.json "$URL")

# Check the HTTP status code
if [[ "$response" -ne 200 ]]; then
  echo "Error: Failed to fetch data from $URL. HTTP status code: $response"
  rm -f temp.json
  exit 1
fi

# Use jq to filter and extract the relatives
relatives=$(jq -r ".[] | select(.id == \"$HERO_ID\") | .relatives" temp.json)

# Cleanup temporary file
rm -f temp.json

# Check if relatives were found
if [[ -z "$relatives" ]]; then
  echo "Relatives for hero with ID $HERO_ID:"
  echo "$relatives"
else
  echo "No relatives found for hero with ID: $HERO_ID"
fi
