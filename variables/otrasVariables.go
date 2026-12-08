package variables

import (
	"fmt"
	"strconv"
	"time"
)

var Nombre string
var Estado bool
var Sueldo float32
var Fecha time.Time

func OtrasVariables() {
	Nombre = "Jaime Fco. Borre Pascuales"
	Estado = true
	Sueldo = 908.098
	Fecha = time.Now().UTC()

	fmt.Println("Nombre :", Nombre)
	fmt.Println("Estado :", true)
	fmt.Println("Sueldo :", Sueldo)
	fmt.Println("Fecha :", Fecha)
}

func DeIntString(numero int) (bool, string) {
	texto := strconv.Itoa(numero)

	return  true, texto
}
