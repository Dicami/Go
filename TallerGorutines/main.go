package main

import (
	"fmt"
	"math"
)

func maximo(nums []int, salida chan int) {
	if len(nums) == 0 {
		salida <- 0
		return
	}

	mayor := math.Inf(-1)
	for _, n := range nums {
		mayor = math.Max(mayor, float64(n))
	}
	salida <- int(mayor)
}

func producto(nums []int, salida chan int) {
	if len(nums) == 0 {
		salida <- 0
		return
	}

	total := 1
	for _, n := range nums {
		total = total * n
	}
	salida <- total
}

func pares(nums []int, salida chan int) {
	cantidad := 0
	for _, n := range nums {
		if n%2 == 0 {
			cantidad = cantidad + 1
		}
	}
	salida <- cantidad
}

func main() {
	nums := []int{4, 7, 2, 9, 6, 3}

	salidaMax := make(chan int)
	salidaProd := make(chan int)
	salidaPares := make(chan int)

	go maximo(nums, salidaMax)
	go producto(nums, salidaProd)
	go pares(nums, salidaPares)

	valMax := <-salidaMax
	valProd := <-salidaProd
	valPares := <-salidaPares

	fmt.Println("Lista:", nums)
	fmt.Println("Máximo:", valMax)
	fmt.Println("Producto:", valProd)
	fmt.Println("Pares:", valPares)
}
