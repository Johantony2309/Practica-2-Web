package main

import "fmt"

func main() {
	var x, y float64
	var oper string
	var opcion string

	historial := ""
	contador := 0

	fmt.Println("==== CALCULADORA CIENTÍFICA v1.0 ====")

	for {
		// Entrada de datos
		fmt.Print("\nIngresa el primer número: ")
		fmt.Scanln(&x)

		fmt.Print("Ingresa el segundo número: ")
		fmt.Scanln(&y)

		fmt.Print("Ingresa la operación (+, -, *, /, ^, !): ")
		fmt.Scanln(&oper)

		var resultado float64
		var linea string

		switch oper {

		case "+":
			resultado = x + y
			linea = fmt.Sprintf("%.2f + %.2f = %.2f", x, y, resultado)

		case "-":
			resultado = x - y
			linea = fmt.Sprintf("%.2f - %.2f = %.2f", x, y, resultado)

		case "*":
			resultado = x * y
			linea = fmt.Sprintf("%.2f * %.2f = %.2f", x, y, resultado)

		case "/":
			if y == 0 {
				fmt.Println("Error: no se puede dividir entre cero")
				continue
			}
			resultado = x / y
			linea = fmt.Sprintf("%.2f / %.2f = %.2f", x, y, resultado)

		case "^":
			if y < 0 {
				fmt.Println("Error: el exponente debe ser positivo")
				continue
			}
			resultado = 1
			for i := 0; i < int(y); i++ {
				resultado *= x
			}
			linea = fmt.Sprintf("%.2f ^ %.0f = %.2f", x, y, resultado)

		case "!":
			if x < 0 {
				fmt.Println("Error: factorial inválido")
				continue
			}
			resultado = 1
			if int(x) == 0 {
				resultado = 1
			} else {
				for i := 1; i <= int(x); i++ {
					resultado *= float64(i)
				}
			}
			linea = fmt.Sprintf("%.0f ! = %.0f", x, resultado)

		default:
			fmt.Println("Error: operación no reconocida")
			continue
		}

		// Mostrar resultado
		fmt.Println("Resultado:", linea)

		// Guardar en historial
		contador++
		historial = historial + fmt.Sprintf("%d) %s\n", contador, linea)

		// Preguntar si continúa
		fmt.Print("¿Otra operación? (s/n): ")
		fmt.Scanln(&opcion)

		if opcion == "n" || opcion == "N" {
			break
		}
	}

	// Mostrar historial
	fmt.Println("\n==== HISTORIAL DE OPERACIONES ====")
	fmt.Print(historial)
	fmt.Printf("Total de operaciones realizadas: %d\n", contador)
	fmt.Println("¡Hasta luego!")
}
