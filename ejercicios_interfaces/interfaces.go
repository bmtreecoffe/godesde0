package ejercicios_interfaces

import (
	"fmt"

	"github.com/bmtreecoffe/godesde0/interfaces"
)

func HumanosRespirando(h interfaces.Humano) {
	h.Respirar()
	fmt.Printf("Soy un/a %s, y estoy respirando \n", h.Sexo())
}
