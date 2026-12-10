package teclado

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var (
	numero1 int
	numero2 int
	leyenda string
	err error
)

func IngresoDatos() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Ingrese numero 1: ")
	if scanner.Scan() {
		numero1, err = strconv.Atoi(scanner.Text())
		if err != nil {
			panic("El dato es incorrecto. "+ err.Error())
		}
	}

	fmt.Println("Ingrese numero 2: ")
	if scanner.Scan() {
		numero2, err = strconv.Atoi(scanner.Text())
		if err != nil {
			panic("El dato es incorrecto. "+ err.Error())
		}
	}

	fmt.Println("Ingrese la leyenda: ")
	if scanner.Scan() {
		leyenda = scanner.Text()
	}

	fmt.Println(leyenda, numero1*numero2)
}