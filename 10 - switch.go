package main

import (
	"fmt" 
)

func main(){

	var n1 int = 20

	switch n1{
		case 20: 
			fmt.Println("Eh 20")
		case 15:
			fmt.Println("Eh 15")
		case 30:
			fmt.Println("Eh 30")
		default:
			fmt.Println("Numero invalido")
	}

}