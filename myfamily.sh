#!/bin/bash

# URL containing the superhero data
URL="https://01.tomorrow-school.ai/assets/superhero/all.json"

# Check if HERO_ID is set
if [[ -z "$HERO_ID" ]]; then
  echo "Error: HERO_ID is not set. Please set it and try again."
  exit 1
fi

# Fetch the JSON data using curl with error handling
response=$(curl -s "$URL" -o /dev/null -w "%{http_code}" 2>&1)

if [[ "$response" -ne 200 ]]; then
  echo "Error: Failed to fetch data from $URL. HTTP status code: $response"
  exit 1
fi

# Use jq to filter and extract the relatives
relatives=$(curl -s "$URL" | jq -r ".[] | select(.id == \"$HERO_ID\") | .relatives")

# Check if relatives were found
if [[ -z "$relatives" ]]; then
  echo "No relatives found for hero with ID: $HERO_ID"
else
  echo "Relatives for hero with ID $HERO_ID:"
  echo "$relatives"
fi