package main

import (
	"fmt"
)

func main() {
	fmt.Println("Introduce cuantos casos de pruebas quieres hacer")
	var casosPrueba int
	fmt.Scan(&casosPrueba)

	for i := 0; i < casosPrueba; i++ {
		fmt.Println("Introduce tu edad en segundos")
		var edadSegundos int
		fmt.Scan(&edadSegundos)
		//Pasar este numero a binario y contar el numero de unos
		numeroUnos := 0
		numeroBinario := fmt.Sprintf("%b", edadSegundos)
		for _, char := range numeroBinario {
			if char == '1' {
				numeroUnos++
			}
		}

		fmt.Println(numeroUnos)
	}
}
