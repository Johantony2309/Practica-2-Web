package main

import "fmt"

func main() {
	var nombre string
	var nota1, nota2, nota3 float64
	var promedio float64

	fmt.Print("¿Cómo te llamas?: ")
	fmt.Scanln(&nombre)

	fmt.Print("Ingresa tu nota 1: ")
	fmt.Scanln(&nota1)

	fmt.Print("Ingresa tu nota 2: ")
	fmt.Scanln(&nota2)

	fmt.Print("Ingresa tu nota 3: ")
	fmt.Scanln(&nota3)

	promedio = (nota1 + nota2 + nota3) / 3

	fmt.Printf("\n%s, su promedio que tiene es: %.2f\n", nombre, promedio)

	if promedio >= 7 {
		fmt.Println("Estado esta: Aprobado su Materia")
	} else if promedio >= 5 {
		fmt.Println("Estado esta: Supletorio en su Materia")
	} else {
		fmt.Println("Estado esta: Reprobado su Materia")
	}
}
