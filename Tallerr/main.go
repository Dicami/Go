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
	fmt.Println("ID:", p.ID, "Precio:", p.Precio, "Cantidad:", p.Cantidad)
	return "Nombre: " + p.Nombre
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	fmt.Println("Garantia meses:", e.GarantiaMeses)
	return e.ProductoBase.MostrarInfo()
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return a.ProductoBase.MostrarInfo() + ", Expiracion: " + a.FechaExpiracion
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
	productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.productos = append(inv.productos, p)
}

func (inv Inventario) ListarProductos() {
	for _, p := range inv.productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	inv := Inventario{}

	prod1 := NuevoProductoElectronico(1, "Teclado Mecanico", 45.50, 10, 12)
	prod2 := NuevoProductoAlimento(2, "Leche Entera", 1.25, 30, "2026-12-15")
	prod3 := NuevoProductoElectronico(3, "Mouse Inalambrico", 22.00, 15, 6)

	inv.AgregarProducto(prod1)
	inv.AgregarProducto(prod2)
	inv.AgregarProducto(prod3)

	inv.ListarProductos()
}
