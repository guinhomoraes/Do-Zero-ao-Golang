package main

import (
	"fmt" 
)

func main(){

	var n1,n2 int

	n1 = 5
	n2 = 8

	//Operadores Relacionais
	//== != > < >= <=
	fmt.Println("n1 == n2 =", n1 == n2) //igual
	fmt.Println("n1 != n2 =",n1 != n2) //diferente
	fmt.Println("n1 > n2 =",n1 > n2) //maior que
	fmt.Println("n1 < n2 =",n1 < n2) // menor que
	fmt.Println("n1 >= n2 =",n1 >= n2) // maior ou igual
	fmt.Println("n1 <= n2 =",n1 <= n2) // menor ou igual
}