export HERO_ID=1
curl -s https://01.tomorrow-school.ai/assets/superhero/all.json | \
jq -r ".[] | select(.id == $HERO_ID) | .relatives // \"No relatives found\""
