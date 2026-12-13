package mapas

import "fmt"

func MostrarMapas() {
	paises := make(map[string]string)

	paises["Colombia"] = "Bogota"
	paises["Mexico"] = "Mexico"
	//fmt.Println(paises)

	campeonato := map[string]int{
		"Junior":         23,
		"Nacional":       32,
		"Real Cartagena": 12,
	}

	// Recorrer un Map

	for equipo, puntaje := range campeonato {
		fmt.Printf("Equipo: %s, tiene un puntaje de %d\n", equipo, puntaje)
	}

	// Eliminar un Map
	delete(campeonato, "Real Cartagena")
	fmt.Println(campeonato)

	// Consulta de un Map
	puntaje, existe := campeonato["Junior"]
	fmt.Printf("El puntaje capturado es: %d, exite : %t", puntaje, existe)
}
