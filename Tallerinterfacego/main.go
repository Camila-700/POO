package main

import "fmt"

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("%s | Garantía: %d meses",
		e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("%s | Fecha de expiración: %s",
		a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}
}

type Inventario struct {
	Productos []InformacionProducto
}

func (i *Inventario) AgregarProducto(p InformacionProducto) {
	i.Productos = append(i.Productos, p)
}

func (i Inventario) ListarProductos() {
	fmt.Println("===== INVENTARIO DE PRODUCTOS =====")

	for _, producto := range i.Productos {
		fmt.Println(producto.MostrarInfo())
	}
}

func main() {
	inventario := Inventario{}

	producto1 := NuevoProductoElectronico(1, "Laptop", 850.00, 10, 24)
	producto2 := NuevoProductoElectronico(2, "Celular", 350.00, 15, 12)
	producto3 := NuevoProductoAlimento(3, "Leche", 1.25, 30, "2026-12-20")
	producto4 := NuevoProductoAlimento(4, "Arroz", 2.50, 50, "2027-06-15")

	inventario.AgregarProducto(producto1)
	inventario.AgregarProducto(producto2)
	inventario.AgregarProducto(producto3)
	inventario.AgregarProducto(producto4)

	inventario.ListarProductos()
}
