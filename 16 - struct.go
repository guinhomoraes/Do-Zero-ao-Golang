package main

import (
	"fmt" 
)

func main(){

	type Cordenada struct{
		x int
		y int
	}

	cord := Cordenada{1,2}

	cord.x = 5
	cord.y = 12

	fmt.Println(cord.x)
	fmt.Println(cord.y)

}