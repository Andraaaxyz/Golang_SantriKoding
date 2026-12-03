package main

import "fmt"

func main() {
	//operator aritmatika
	fmt.Println("=== OPERATOR ARITMATIKA ===")
	a := 10
	b := 2

	fmt.Print(a + b)
	fmt.Print(a - b)
	fmt.Print(a * b)
	fmt.Print(a / b)
	fmt.Print(a % b)

	//operator perbandingan
	fmt.Println("\n=== OPERATOR PERBANDINGAN ===")
	x := 5
	y := 10

	fmt.Print(x == y)
	fmt.Print(x != y)
	fmt.Print(x < y)
	fmt.Print(x > y)
	fmt.Print(x <= y)
	fmt.Print(x >= y)

	//operator logika
	fmt.Println("\n=== OPERATOR LOGIKA ===")
	z := true
	v := false

	fmt.Print(z && v)
	fmt.Print(z || v)
	fmt.Print(!v)
}