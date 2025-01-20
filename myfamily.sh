#!/bin/bash

# URL containing the superhero data
URL="https://01.tomorrow-school.ai/assets/superhero/all.json"

# Ensure HERO_ID is set
if [ -z "$HERO_ID" ]; then
  echo "Error: HERO_ID is not set. Please set it and try again."
  exit 1
fi

# Fetch the JSON data and filter it using jq
curl -s "$URL" | \
  jq -r ".[] | select(.id == $HERO_ID) | .relatives"
