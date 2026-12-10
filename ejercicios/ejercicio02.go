package ejercicios

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Multiplicar solicita un número entero (hasta 3 intentos) e imprime su tabla del 1 al 10.
func Multiplicar() string {
	var texto string
	numero, ok := leerEntero("Número: ", 3)
	if !ok {
		fmt.Println("Has agotado tus tres intentos.")
		return texto
	}

	fmt.Printf("\nTabla de multiplicar del %d:\n", numero)
	for i := 1; i <= 10; i++ {
		texto += fmt.Sprintf("%d x %d = %d\n", numero, i, numero*i)
	}

	return texto
}

func leerEntero(prompt string, maxIntentos int) (int, bool) {
	scanner := bufio.NewScanner(os.Stdin)

	for intento := 1; intento <= maxIntentos; intento++ {
		fmt.Printf("[%d/%d] %s", intento, maxIntentos, prompt)

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "Error leyendo la entrada: %v\n", err)
			}
			return 0, false
		}

		entrada := strings.TrimSpace(scanner.Text())
		if n, err := strconv.Atoi(entrada); err == nil {
			return n, true
		}

		fmt.Println("Entrada inválida. Por favor digita solo números enteros.")
	}

	return 0, false
}
