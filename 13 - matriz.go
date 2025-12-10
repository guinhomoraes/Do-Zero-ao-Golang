package main

import (
	"fmt" 
)

func main(){

	numeros := [2][2]int{
		{1,2},
		{3,4},
	}
	
	for i:=0; i < len(numeros); i++ {
		for c:= 0; c < len(numeros[i]); c++ {
			numeros[i][c]+= 10
			fmt.Println(numeros[i][c])
		}
	}

	

}