awk '{ /Users/Guest/piscinego }' 
awk 'NR % 2 == 1 { print }' $(ls -l)