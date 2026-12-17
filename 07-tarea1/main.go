package main

import "fmt"

// Estructura del autor
type Autor struct {
	Nombre string
	Pais   string
}

// Estructura del libro
type Libro struct {
	Titulo  string
	Paginas int
	Precio  float64
	Autor   Autor
}

// Descuento mediante copia
func aplicarDescuentoCopia(l Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}

// Descuento mediante puntero
func aplicarDescuento(l *Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}

func main() {
	// Crear libro con nombres de campos
	l1 := Libro{
		Titulo:  "Cuentos de la luna",
		Paginas: 180,
		Precio:  12.5,
	}

	fmt.Printf("%+v\n", l1)

	// Crear libro de forma posicional
	l2 := Libro{"Atlas del mar", 320, 25, Autor{"Rosa Vega", "Peru"}}

	fmt.Printf("%+v\n", l2)

	// Modificar el precio del primer libro
	l1.Precio = 10
	fmt.Println(l1.Titulo, l1.Precio)

	// Descuento mediante copia
	aplicarDescuentoCopia(l2, 20)
	fmt.Println("copia:", l2.Precio)

	// Descuento mediante puntero
	aplicarDescuento(&l2, 20)
	fmt.Println("puntero:", l2.Precio)

	// Asignar autor al primer libro
	l1.Autor = Autor{
		Nombre: "Ana Mora",
		Pais:   "Chile",
	}

	// Mostrar los libros con sus autores
	fmt.Printf("%s de %s (%s)\n", l1.Titulo, l1.Autor.Nombre, l1.Autor.Pais)
	fmt.Printf("%s de %s (%s)\n", l2.Titulo, l2.Autor.Nombre, l2.Autor.Pais)
}