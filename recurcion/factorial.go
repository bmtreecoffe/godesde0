package recurcion

import "fmt"

func factorial(n int) int {

	if n < 1 {
		return 1
	}

	return n * factorial(n-1)
}

func Contenedor() {
	fmt.Println("Factorial: ", factorial(10))
}
