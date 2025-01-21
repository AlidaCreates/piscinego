#!/bin/bash

# Check if HERO_ID is set
: "${HERO_ID:?Error: HERO_ID is not set. Usage: export HERO_ID=<id>}"

# Fetch and display relatives
curl -s "https://01.tomorrow-school.ai/assets/superhero/all.json" | 
jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .connections.relatives // "No family information found"'
