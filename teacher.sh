export INTERVIEW_NUMBER=$(grep -oP 'Key Interview Number: \K\d+' mystery/interviews.txt)

echo "The key interview number is: $INTERVIEW_NUMBER"

echo "The content of the interview:"
sed -n "${INTERVIEW_NUMBER}p" mystery/interviews.txt

echo "The main suspect is: $MAIN_SUSPECT"
