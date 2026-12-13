package arreglos_slices

import "fmt"

var tabla [10]int = [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
var matriz [20][30]int

func Arreglos() {

	for i := 0; i < len(tabla); i++ {
		fmt.Printf("Tabla[%d] = %d\n", i, tabla[i])
	}

	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			fmt.Print(matriz[i][j], " ")
		}
		fmt.Print("\n")
	}
}
