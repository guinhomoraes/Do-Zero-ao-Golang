package main

import (
	"fmt" 
)

func main(){

	var n1,n2 int

	n1 = 9
	n2 = 8

	//Operadores Lógicos = (&& - and || - or ! - not)

	//operador AND - && ( V - V) = true
	fmt.Println(n1 != n2 && n1 > n2)

	//operador OR - || ( V or V) = true
	fmt.Println(n1 == n2 || n1 > n2)

	//operador NOT - || !( V) = inverso
	fmt.Println(!(n1 == n2))

}