
package main

import "fmt"

func encontrarMaximo(numeros []int, canal chan int) {
	maximo := numeros[0]

	for _, num := range numeros {
		if num > maximo {
			maximo = num
		}
	}

	canal <- maximo
}

func calcularProducto(numeros []int, canal chan int) {   
	producto := 1

	for _, num := range numeros {
		producto *= num
	}

	canal <- producto
}

func contarPares(numeros []int, canal chan int) {
	contador := 0

	for _, num := range numeros {
		if num%2 == 0 {
			contador++
		}
	}

	canal <- contador
}

func main() {
	var cantidad int

	fmt.Print("Ingrese la cantidad de numeros: ")
	fmt.Scan(&cantidad)

	if cantidad <= 0 {
		fmt.Println("Debe ingresar una cantidad mayor que cero.")
		return
	}

	numeros := make([]int, cantidad)

	for i := 0; i < cantidad; i++ {
		fmt.Printf("Ingrese el numero %d: ", i+1)
		fmt.Scan(&numeros[i])
	}

	canalMaximo := make(chan int)
	canalProducto := make(chan int)
	canalPares := make(chan int)

	go encontrarMaximo(numeros, canalMaximo)
	go calcularProducto(numeros, canalProducto)
	go contarPares(numeros, canalPares)

	maximo := <-canalMaximo
	producto := <-canalProducto
	pares := <-canalPares

	fmt.Println("\n--- RESULTADOS ---")
	fmt.Println("Lista de numeros:", numeros)
	fmt.Println("Numero maximo:", maximo)
	fmt.Println("Producto de los elementos:", producto)
	fmt.Println("Cantidad de numeros pares:", pares)
}  