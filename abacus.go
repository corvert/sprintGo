package main

import "fmt"

func main(){
	fmt.Println(Abacus(4,2))
}

func Abacus(a int, b int) int{
	return a/b
}