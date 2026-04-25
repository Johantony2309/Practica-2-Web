package cafeteria

import "errors"

var (
	ErrClienteNoEncontrado  = errors.New("cliente no encontrado")
	ErrProductoNoEncontrado = errors.New("producto no encontrado")
	ErrStockInsuficiente    = errors.New("stock insuficiente")
	ErrSaldoInsuficiente    = errors.New("saldo insuficiente del cliente")
)

type Repository interface {
	GuardarCliente(cliente Cliente) error
	ObtenerCliente(id int) (Cliente, error)
	ListarClientes() []Cliente
	GuardarProducto(producto Producto) error
	ObtenerProducto(id int) (Producto, error)
	ListarProductos() []Producto
	RegistrarPedido(clienteID, productoID, cantidad int) (Pedido, error)
	ListarPedidos() []Pedido
}

type Categoria struct {
	ID     int
	Nombre string
}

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
	Categoria Categoria
}

type Pedido struct {
	ID       int
	Cliente  Cliente
	Producto Producto
	Cantidad int
	Total    float64
}

type RepoMemoria struct {
	clientes  []Cliente
	productos []Producto
	pedidos   []Pedido
}

func NewRepoMemoria() *RepoMemoria { return &RepoMemoria{} }

func (r *RepoMemoria) GuardarCliente(c Cliente) error {
	r.clientes = append(r.clientes, c)
	return nil
}

func (r *RepoMemoria) ObtenerCliente(id int) (Cliente, error) {
	for _, c := range r.clientes {
		if c.ID == id {
			return c, nil
		}
	}
	return Cliente{}, ErrClienteNoEncontrado
}

func (r *RepoMemoria) ListarClientes() []Cliente { return r.clientes }

func (r *RepoMemoria) GuardarProducto(p Producto) error {
	r.productos = append(r.productos, p)
	return nil
}

func (r *RepoMemoria) ObtenerProducto(id int) (Producto, error) {
	for _, p := range r.productos {
		if p.ID == id {
			return p, nil
		}
	}
	return Producto{}, ErrProductoNoEncontrado
}

func (r *RepoMemoria) ListarProductos() []Producto { return r.productos }
func (r *RepoMemoria) ListarPedidos() []Pedido     { return r.pedidos }

func (r *RepoMemoria) RegistrarPedido(cID, pID, cant int) (Pedido, error) {
	c, errC := r.ObtenerCliente(cID)
	if errC != nil {
		return Pedido{}, errC
	}
	p, errP := r.ObtenerProducto(pID)
	if errP != nil {
		return Pedido{}, errP
	}

	if p.Stock < cant {
		return Pedido{}, ErrStockInsuficiente
	}
	total := p.Precio * float64(cant)
	if c.Saldo < total {
		return Pedido{}, ErrSaldoInsuficiente
	}

	for i := range r.productos {
		if r.productos[i].ID == pID {
			r.productos[i].Stock -= cant
		}
	}
	for i := range r.clientes {
		if r.clientes[i].ID == cID {
			r.clientes[i].Saldo -= total
		}
	}

	nuevoPedido := Pedido{ID: len(r.pedidos) + 1, Cliente: c, Producto: p, Cantidad: cant, Total: total}
	r.pedidos = append(r.pedidos, nuevoPedido)
	return nuevoPedido, nil
}

var _ Repository = (*RepoMemoria)(nil)
