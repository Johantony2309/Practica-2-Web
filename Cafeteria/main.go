package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Cliente struct {
	ID      int
	Nombre  string
	Carrera string
	Saldo   float64
}

type Producto struct {
	ID        int
	Nombre    string
	Precio    float64
	Stock     int
	Categoria string
}

type Pedido struct {
	ID         int
	ClienteID  int
	ProductoID int
	Cantidad   int
	Total      float64
	Fecha      string
}

func ListarCliente(clientes []Cliente) {
	if len(clientes) == 0 {
		fmt.Println("No hay clientes")
		return
	}
	for _, c := range clientes {
		fmt.Printf("ID:%d | %s | %s | Saldo: %.2f\n",
			c.ID, c.Nombre, c.Carrera, c.Saldo)
	}
}

func BuscarClienteporID(clientes []Cliente, id int) int {
	for i, c := range clientes {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func AgregarCliente(clientes []Cliente, nuevo Cliente) []Cliente {
	return append(clientes, nuevo)
}

func EliminarCliente(clientes []Cliente, id int) []Cliente {
	idx := BuscarClienteporID(clientes, id)
	if idx == -1 {
		fmt.Println("Cliente no encontrado")
		return clientes
	}
	return append(clientes[:idx], clientes[idx+1:]...)
}

func ListarProducto(productos []Producto) {
	if len(productos) == 0 {
		fmt.Println("No hay productos")
		return
	}
	for _, p := range productos {
		fmt.Printf("ID:%d | %s | %s | $%.2f | Stock:%d\n",
			p.ID, p.Nombre, p.Categoria, p.Precio, p.Stock)
	}
}

func BuscarProductoPorID(productos []Producto, id int) int {
	for i, p := range productos {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func AgregarProducto(productos []Producto, nuevo Producto) []Producto {
	return append(productos, nuevo)
}

func EliminarProducto(productos []Producto, id int) []Producto {
	idx := BuscarProductoPorID(productos, id)
	if idx == -1 {
		fmt.Println("Producto no encontrado")
		return productos
	}
	return append(productos[:idx], productos[idx+1:]...)
}

func DescontarSaldo(cliente *Cliente, monto float64) error {
	if monto < 0 {
		return errors.New("monto inválido")
	}
	if cliente.Saldo < monto {
		return errors.New("saldo insuficiente")
	}
	cliente.Saldo -= monto
	return nil
}

func DescontarStock(producto *Producto, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("cantidad inválida")
	}
	if producto.Stock < cantidad {
		return errors.New("stock insuficiente")
	}
	producto.Stock -= cantidad
	return nil
}

func RegistrarPedido(
	clientes []Cliente,
	productos []Producto,
	pedidos []Pedido,
	clienteID int,
	productoID int,
	cantidad int,
	fecha string,
) ([]Pedido, error) {

	idxC := BuscarClienteporID(clientes, clienteID)
	if idxC == -1 {
		return pedidos, errors.New("cliente no encontrado")
	}

	idxP := BuscarProductoPorID(productos, productoID)
	if idxP == -1 {
		return pedidos, errors.New("producto no encontrado")
	}

	total := productos[idxP].Precio * float64(cantidad)

	err := DescontarStock(&productos[idxP], cantidad)
	if err != nil {
		return pedidos, err
	}

	err = DescontarSaldo(&clientes[idxC], total)
	if err != nil {
		productos[idxP].Stock += cantidad
		return pedidos, err
	}

	nuevo := Pedido{
		ID:         len(pedidos) + 1,
		ClienteID:  clienteID,
		ProductoID: productoID,
		Cantidad:   cantidad,
		Total:      total,
		Fecha:      fecha,
	}

	pedidos = append(pedidos, nuevo)

	return pedidos, nil
}

func PedidosDeCliente(pedidos []Pedido, clientes []Cliente, productos []Producto, clienteID int) {

	idxC := BuscarClienteporID(clientes, clienteID)
	if idxC == -1 {
		fmt.Println("Cliente no existe")
		return
	}

	fmt.Println("\nPedidos de:", clientes[idxC].Nombre)

	totalGeneral := 0.0
	encontrado := false

	for _, ped := range pedidos {
		if ped.ClienteID == clienteID {

			idxP := BuscarProductoPorID(productos, ped.ProductoID)
			nombreProducto := "Desconocido"
			if idxP != -1 {
				nombreProducto = productos[idxP].Nombre
			}

			fmt.Printf("Pedido %d | %s | Cant:%d | Total: %.2f | Fecha:%s\n",
				ped.ID, nombreProducto, ped.Cantidad, ped.Total, ped.Fecha)

			totalGeneral += ped.Total
			encontrado = true
		}
	}

	if !encontrado {
		fmt.Println("No tiene pedidos")
		return
	}

	fmt.Printf("Total gastado: %.2f\n", totalGeneral)
}

func leerLinea(lector *bufio.Reader) string {
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

func leerEntero(lector *bufio.Reader, msg string) int {
	fmt.Print(msg)
	valor, _ := strconv.Atoi(leerLinea(lector))
	return valor
}

func leerFloat(lector *bufio.Reader, msg string) float64 {
	fmt.Print(msg)
	valor, _ := strconv.ParseFloat(leerLinea(lector), 64)
	return valor
}

func mostrarMenu() {
	fmt.Println("\n Cafeteria")
	fmt.Println("1. Listar clientes")
	fmt.Println("2. Listar productos")
	fmt.Println("3. Agregar cliente")
	fmt.Println("4. Agregar producto")
	fmt.Println("5. Registrar pedido")
	fmt.Println("6. Ver pedidos de cliente")
	fmt.Println("0. Salir")
}

func main() {

	clientes := []Cliente{
		{1, "Carlos Bailon", "Derecho", 25},
		{2, "Johantony Cedeño", "Medicina", 10},
	}

	productos := []Producto{
		{1, "Cafe", 1.25, 50, "Bebida"},
		{2, "Sandwich", 3.50, 30, "Comida"},
	}

	pedidos := []Pedido{}

	lector := bufio.NewReader(os.Stdin)

	for {
		mostrarMenu()
		op := leerEntero(lector, "Opción: ")

		switch op {

		case 1:
			ListarCliente(clientes)

		case 2:
			ListarProducto(productos)

		case 3:
			id := leerEntero(lector, "ID: ")
			fmt.Print("Nombre: ")
			nombre := leerLinea(lector)
			fmt.Print("Carrera: ")
			carrera := leerLinea(lector)
			saldo := leerFloat(lector, "Saldo: ")

			clientes = AgregarCliente(clientes, Cliente{id, nombre, carrera, saldo})

		case 4:
			id := leerEntero(lector, "ID: ")
			fmt.Print("Nombre: ")
			nombre := leerLinea(lector)
			precio := leerFloat(lector, "Precio: ")
			stock := leerEntero(lector, "Stock: ")
			fmt.Print("Categoria: ")
			categoria := leerLinea(lector)

			productos = AgregarProducto(productos, Producto{id, nombre, precio, stock, categoria})

		case 5:
			cid := leerEntero(lector, "Cliente ID: ")
			pid := leerEntero(lector, "Producto ID: ")
			cant := leerEntero(lector, "Cantidad: ")
			fmt.Print("Fecha: ")
			fecha := leerLinea(lector)

			var err error
			pedidos, err = RegistrarPedido(clientes, productos, pedidos, cid, pid, cant, fecha)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Pedido registrado")
			}

		case 6:
			id := leerEntero(lector, "ID Cliente: ")
			PedidosDeCliente(pedidos, clientes, productos, id)

		case 0:
			fmt.Println("Hasta luego")
			return

		default:
			fmt.Println("Opción inválida")
		}
	}
}
