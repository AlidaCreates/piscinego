export INTERVIEW_NUMBER=$(grep -oP 'SEE INTERVIEW #\K\d+' mystery/interviwes)

echo "$INTERVIEW_NUMBER"

echo "The content of the interview #$INTERVIEW_NUMBER:"
cat "mystery/interviwes/interview-$INTERVIEW_NUMBER"

export MAIN_SUSPECT="Dartey Henv"
echo "The main suspect is: $MAIN_SUSPECT"
