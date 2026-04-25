package main

import (
	"fmt"
	"semana03-taller-relaciones/internal/cafeteria"
)

func main() {
	var repo cafeteria.Repository = cafeteria.NewRepoMemoria()

	// Datos iniciales
	repo.GuardarCliente(cafeteria.Cliente{ID: 1, Nombre: "Ana", Carrera: "Sistemas", Saldo: 50.0})
	repo.GuardarProducto(cafeteria.Producto{
		ID: 101, Nombre: "Café", Precio: 1.5, Stock: 10,
		Categoria: cafeteria.Categoria{ID: 1, Nombre: "Bebidas"},
	})

	for {
		fmt.Println("\n--- MENÚ CAFETERÍA CEDEÑO GOMEZ ---")
		fmt.Println("1. Listar Productos")
		fmt.Println("2. Comprar (Registrar Pedido)")
		fmt.Println("3. Ver Reporte de Ventas")
		fmt.Println("4. Salir")
		fmt.Print("Seleccione una opción: ")

		var op int
		fmt.Scan(&op)

		switch op {
		case 1:
			fmt.Println("\nID | Nombre | Categoría | Stock | Precio")
			for _, p := range repo.ListarProductos() {
				fmt.Printf("%d | %s | %s | %d | $%.2f\n", p.ID, p.Nombre, p.Categoria.Nombre, p.Stock, p.Precio)
			}
		case 2:
			var cID, pID, cant int
			fmt.Print("ID Cliente: ")
			fmt.Scan(&cID)
			fmt.Print("ID Producto: ")
			fmt.Scan(&pID)
			fmt.Print("Cantidad: ")
			fmt.Scan(&cant)

			p, err := repo.RegistrarPedido(cID, pID, cant)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				// Demostración de anidamiento (Checkpoint 3)
				fmt.Printf("¡Éxito! Pedido #%d registrado para %s. Total: $%.2f\n", p.ID, p.Cliente.Nombre, p.Total)
			}
		case 3:
			pedidos := repo.ListarPedidos()
			fmt.Printf("\nTotal vendido: $%.2f\n", cafeteria.TotalVendido(pedidos))
			fmt.Printf("Cliente estrella: %s\n", cafeteria.ClienteConMasPedidos(pedidos))
		case 4:
			fmt.Println("Saliendo...")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}
