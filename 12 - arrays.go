package main

import (
	"fmt" 
)

func main(){

	var numeros []int

	numeros = append(numeros,1,2,3,4,5,6,7)

	numerosFiltrados := numeros[:6]

	fmt.Println(numeros)
	fmt.Println(numerosFiltrados)

}