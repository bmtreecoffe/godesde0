package files

import (
	"bufio"
	"fmt"
	"os"

	"github.com/bmtreecoffe/godesde0/ejercicios"
)

var fileName string = "./files/txt/tabla.txt"

func GrabarTabla() {
	var texto string = ejercicios.Multiplicar()
	archivo, err := os.Create(fileName)

	if err != nil {
		fmt.Println("Erros al crear el archivo")
		return
	}

	fmt.Fprintln(archivo, texto)

	archivo.Close()
}

func SumaTabla() {
	var texto string = ejercicios.Multiplicar()
	if !Append(fileName, texto) {
		fmt.Println("Error al concatenar el contenido")
	}

}

func Append(filen string, texto string) bool {
	arch, err := os.OpenFile(fileName, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Error durante el append " + err.Error())
		return false
	}

	_, err = arch.WriteString(texto)
	if err != nil {
		fmt.Println("Error durante el WriteString " + err.Error())
		return false
	}

	arch.Close()

	return true
}

func LeoArchivo() {
	archivo, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error al leer archivo " + err.Error())
		return
	}

	scanner := bufio.NewScanner(archivo)
	for scanner.Scan() {
		registro := scanner.Text()
		fmt.Println("> ", registro)
	}
}
