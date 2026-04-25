package cafeteria

// Suma total vendido
func TotalVendido(pedidos []Pedido) float64 {
	var total float64
	for _, p := range pedidos {
		total += p.Total
	}
	return total
}

// Se busca el cliente con mas pedidos
func ClienteConMasPedidos(pedidos []Pedido) string {
	if len(pedidos) == 0 {
		return "Nadie"
	}
	conteo := make(map[string]int)
	for _, p := range pedidos {
		conteo[p.Cliente.Nombre]++
	}

	max := 0
	nombre := ""
	for k, v := range conteo {
		if v > max {
			max = v
			nombre = k
		}
	}
	return nombre
}
