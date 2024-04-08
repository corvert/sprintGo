VARIABLE=101

if [ ${VARIABLE} -gt 100 ]; then
VARIABLE=100

fi

for((i=1; i<=$VARIABLE; ++i)); do
   echo "$i times I've printed orvetpriimagi"
done