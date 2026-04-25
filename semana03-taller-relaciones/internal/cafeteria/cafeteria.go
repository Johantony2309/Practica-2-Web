package cafeteria

import (
	"errors"
)

// Errores personalizados
var ErrClienteNoEncontrado = errors.New("cliente no encontrado")

// Entidades (Structs Anidados)
type Categoria struct {
	ID     int
	Nombre string
}

type Producto struct {
	ID        int
	Nombre    string
	Precio    float64
	Stock     int
	Categoria Categoria // Relación anidada
}

type Cliente struct {
	ID      int
	Nombre  string
	Carrera string
	Saldo   float64
}

type Pedido struct {
	ID       int
	Cliente  Cliente  // Objeto completo anidado
	Producto Producto // Objeto completo anidado
	Cantidad int
	Total    float64
}

// Repositorio e Interfaz
type Repository interface {
	GuardarProducto(p Producto)
	GuardarCliente(c Cliente)
	ListarProductos() []Producto
	BuscarCliente(id int) (Cliente, error)
	RegistrarPedido(p Pedido)
	ListarPedidos() []Pedido
}

type RepoMemoria struct {
	productos []Producto
	clientes  []Cliente
	pedidos   []Pedido
}

func NewRepoMemoria() *RepoMemoria {
	return &RepoMemoria{}
}

func (r *RepoMemoria) GuardarProducto(p Producto)  { r.productos = append(r.productos, p) }
func (r *RepoMemoria) GuardarCliente(c Cliente)    { r.clientes = append(r.clientes, c) }
func (r *RepoMemoria) ListarProductos() []Producto { return r.productos }
func (r *RepoMemoria) ListarPedidos() []Pedido     { return r.pedidos }

func (r *RepoMemoria) BuscarCliente(id int) (Cliente, error) {
	for _, c := range r.clientes {
		if c.ID == id {
			return c, nil
		}
	}
	return Cliente{}, ErrClienteNoEncontrado
}

func (r *RepoMemoria) RegistrarPedido(p Pedido) {
	r.pedidos = append(r.pedidos, p)
}
