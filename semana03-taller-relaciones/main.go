package main

import (
	"fmt"
	"semana03-taller-relaciones/internal/cafeteria"
)

func main() {
	repo := cafeteria.NewRepoMemoria()

	// Datos iniciales para la prueba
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
			fmt.Println("\nID | Nombre | Categoría | Precio")
			for _, p := range repo.ListarProductos() {
				fmt.Printf("%d | %s | %s | %.2f\n", p.ID, p.Nombre, p.Categoria.Nombre, p.Precio)
			}
		case 2:
			var cID, pID, cant int
			fmt.Print("ID Cliente: ")
			fmt.Scan(&cID)

			cliente, err := repo.BuscarCliente(cID)
			if err != nil {
				fmt.Println("Error:", err) // Aquí se muestra "cliente no encontrado"
				continue
			}

			fmt.Print("ID Producto: ")
			fmt.Scan(&pID)
			// (Simplificado para la demo)
			prod := repo.ListarProductos()[0]

			fmt.Print("Cantidad: ")
			fmt.Scan(&cant)

			nuevoPedido := cafeteria.Pedido{
				ID: 1, Cliente: cliente, Producto: prod, Cantidad: cant, Total: prod.Precio * float64(cant),
			}
			repo.RegistrarPedido(nuevoPedido)
			fmt.Println("¡Venta registrada con éxito!")

		case 3:
			fmt.Println("\n--- REPORTE DE VENTAS ---")
			for _, v := range repo.ListarPedidos() {
				fmt.Printf("Cliente: %s | Producto: %s | Total: %.2f\n",
					v.Cliente.Nombre, v.Producto.Nombre, v.Total)
			}
		case 4:
			return
		}
	}
}
