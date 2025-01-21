#!/bin/bash

# Ensure HERO_ID is set
if [ -z "$HERO_ID" ]; then
  echo "Error: HERO_ID is not set."
  echo "Usage: export HERO_ID=<id>"
  exit 1
fi

# Superhero data URL
URL="https://01.tomorrow-school.ai/assets/superhero/all.json"

# Fetch superhero data and extract family info
family=$(curl -s "$URL" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .connections["relatives"]')

# Check if family info exists
if [ -z "$family" ]; then
  echo "No family information found for HERO_ID=$HERO_ID."
else
  echo "$family"
fi
