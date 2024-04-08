
myCount=$(find . -type d -o -type f | wc -l)
myTotal=$(($myCount*5))
printf "\t\vTotal files * 5 %d\v\n" "$myTotal"
