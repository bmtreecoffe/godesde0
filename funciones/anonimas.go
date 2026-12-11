package funciones

import "fmt"

func Calculos() {

	calculo := func(numero1 int, numero2 int) int {
		return numero1 + numero2
	}

	fmt.Println(calculo(5, 4))

	calculo = func(numero1, numero2 int) int {
		return (numero1 + numero2) * 2
	}

	fmt.Println(calculo(7, 8))
}
