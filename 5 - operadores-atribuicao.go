package main

import (
	"fmt" 
)

func main(){

	//atribuição simples
	var numero1 int = 10

	//declaração curta
	numero2 := 20

	// += -= *= /=
	numero2+=5 // numero2 e somar com 5
	numero2-=3 // numero2 e subtrair 3
	numero2*=2 // numero2 e multiplicar por 3
	numero2/=1 // numero2 e dividir por 1

	fmt.Println("Divisao = ", float64(numero1) / float64(numero2))
}