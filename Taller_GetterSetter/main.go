package main

import "fmt"

type Producto struct {
	id       int
	nombre   string
	precio   float64
	cantidad int
}

func NuevoProducto(id int, nombre string, precio float64, cantidad int) Producto {
	return Producto{id, nombre, precio, cantidad}
}

func (p Producto) GetID() int {
	return p.id
}

func (p Producto) GetNombre() string {
	return p.nombre
}

func (p Producto) GetPrecio() float64 {
	return p.precio
}

func (p Producto) GetCantidad() int {
	return p.cantidad
}

func (p *Producto) SetPrecio(nuevoPrecio float64) {
	p.precio = nuevoPrecio
}

func (p *Producto) SetCantidad(nuevaCantidad int) {
	p.cantidad = nuevaCantidad
}

func (p Producto) MostrarInfo() {
	fmt.Println("ID:", p.GetID())
	fmt.Println("Nombre:", p.GetNombre())
	fmt.Println("Precio:", p.GetPrecio())
	fmt.Println("Cantidad:", p.GetCantidad())
}

type Inventario struct {
	productos map[int]Producto
}

func NuevoInventario() Inventario {
	return Inventario{
		productos: make(map[int]Producto),
	}
}

func (i *Inventario) AgregarProducto(p Producto) {
	i.productos[p.GetID()] = p
}

func (i *Inventario) EliminarProducto(id int) {
	delete(i.productos, id)
}

func (i Inventario) BuscarProducto(id int) (Producto, bool) {
	p, existe := i.productos[id]
	return p, existe
}

func (i Inventario) ListarProductos() {
	for _, p := range i.productos {
		p.MostrarInfo()
		fmt.Println("-------------")
	}
}

func main() {
	inventario := NuevoInventario()
	opcion := -1

	for opcion != 0 {
		fmt.Println("\n--- INVENTARIO ---")
		fmt.Println("1. Agregar producto")
		fmt.Println("2. Buscar producto")
		fmt.Println("3. Listar productos")
		fmt.Println("4. Actualizar precio")
		fmt.Println("5. Actualizar cantidad")
		fmt.Println("6. Eliminar producto")
		fmt.Println("0. Salir")
		fmt.Print("Seleccione una opción: ")
		fmt.Scan(&opcion)

		switch opcion {
		case 1:
			var id, cantidad int
			var nombre string
			var precio float64

			fmt.Print("ID: ")
			fmt.Scan(&id)
			fmt.Print("Nombre: ")
			fmt.Scan(&nombre)
			fmt.Print("Precio: ")
			fmt.Scan(&precio)
			fmt.Print("Cantidad: ")
			fmt.Scan(&cantidad)

			p := NuevoProducto(id, nombre, precio, cantidad)
			inventario.AgregarProducto(p)
			fmt.Println("Producto agregado.")

		case 2:
			var id int
			fmt.Print("Ingrese el ID: ")
			fmt.Scan(&id)

			p, existe := inventario.BuscarProducto(id)
			if existe {
				p.MostrarInfo()
			} else {
				fmt.Println("Producto no encontrado.")
			}

		case 3:
			inventario.ListarProductos()

		case 4:
			var id int
			var precio float64

			fmt.Print("ID del producto: ")
			fmt.Scan(&id)

			p, existe := inventario.BuscarProducto(id)
			if existe {
				fmt.Print("Nuevo precio: ")
				fmt.Scan(&precio)
				p.SetPrecio(precio)
				inventario.AgregarProducto(p)
				fmt.Println("Precio actualizado.")
			} else {
				fmt.Println("Producto no encontrado.")
			}

		case 5:
			var id, cantidad int

			fmt.Print("ID del producto: ")
			fmt.Scan(&id)

			p, existe := inventario.BuscarProducto(id)
			if existe {
				fmt.Print("Nueva cantidad: ")
				fmt.Scan(&cantidad)
				p.SetCantidad(cantidad)
				inventario.AgregarProducto(p)
				fmt.Println("Cantidad actualizada.")
			} else {
				fmt.Println("Producto no encontrado.")
			}

		case 6:
			var id int
			fmt.Print("ID del producto: ")
			fmt.Scan(&id)

			_, existe := inventario.BuscarProducto(id)
			if existe {
				inventario.EliminarProducto(id)
				fmt.Println("Producto eliminado.")
			} else {
				fmt.Println("Producto no encontrado.")
			}

		case 0:
			fmt.Println("Saliendo del inventario.")

		default:
			fmt.Println("Opción no válida.")
		}
	}
}
