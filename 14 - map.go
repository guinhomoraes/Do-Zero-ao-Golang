package main

import (
	"fmt" 
)

func main(){

	notas := make(map[string]float64)

	//atribuindo valores
	notas["Guilherme"] = 8.5
	notas["Jose"] = 9.5

	fmt.Println(notas)

	// verificar se a posicao existe dentro o map
	value, existe := notas["Jose"]

	fmt.Println(value, existe)

	//remover item do map
	delete(notas,"Jose")

	fmt.Println(notas)

	
	

}