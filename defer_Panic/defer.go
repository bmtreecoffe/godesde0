package defer_panic

import "fmt"

func VemosDefer() {
	defer fmt.Println("Mensaje final")
	fmt.Println("Primer mensajes")
	fmt.Println("Segundo Mensaje")
}
