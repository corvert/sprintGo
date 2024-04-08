
myCount=$(($(find . -type d -o -type f | wc -l)*5))

printf "\t\vTotal files * 5 %d\v\n" "$myCount"
