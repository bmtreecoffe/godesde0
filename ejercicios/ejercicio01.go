package ejercicios

import (
	"fmt"
	"strconv"
)

func Ejercicioo1(texto string) (int, string) {
	numero, err := strconv.Atoi(texto)
	if err != nil {
		msg := fmt.Errorf("no se pudo convertir %q a entero: %w", texto, err).Error()
		return 0, msg
	}

	var mensaje string

	if numero > 100 {
		mensaje = "Numero mayor que 100"
	} else {
		mensaje = "Numero menor que 100"
	}

	return numero, mensaje
}
