package main

import (
	"fmt"

	"github.com/bmtreecoffe/godesde0/variables"
)

func main() {
	variables.Enteros()
	variables.OtrasVariables()
	estado, texto := variables.DeIntString(7654)
	fmt.Println("Estado :", estado)
	fmt.Println("texto :", texto)
}