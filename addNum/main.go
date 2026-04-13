package main

import "fmt"

func add(a int,b int) int{
	c := a+b
	return c
}

func main(){
	fmt.Println(add(1,2))
}