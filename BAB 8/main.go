package main

import "fmt"

//fungsi sederhana tanpa return dan parameter
func sapa() {
    fmt.Println("Halo dari fungsi!")
}

//funsi dengan parameter
func halo(nama string) {
    fmt.Println("Ohayou", nama)
}

func penjumlahan(a, b int) {
	fmt.Print("Hasilnya adalah : ", a + b)
}

//fungsi dengan return value
func perkalian(c, d int) int {
	return c * d
}

//fungsi dengan multiple return
func multiple(e, f int) (int, int) {
	return e + f, e * f
}
//fungsi dengan return bernama
func bagi(g, h int) (total int) {
    total = g / h
    return
}

//memanggil fungsi
func main() {
	fmt.Println("=== FUNGSI TANPA PARAMETER ===")
	sapa()

	fmt.Println("\n=== FUNGSI DENGAN PARAMETER ===")
	halo("Andraaa")
	penjumlahan(12, 5)

	fmt.Println("\n=== FUNGSI DENGAN RETURN VALUE ===")
	hasil := perkalian(5, 4)
	fmt.Println("Hasilnya adalah : ", hasil)

	fmt.Println("\n=== FUNGSI DENGAN MULTIPLE RETURN ===")
	tambah, kali := multiple(9, 8)
	fmt.Println("Hasil penjumlahan : ", tambah)
	fmt.Println("Hasil perkalian : ", kali)

	fmt.Println("\n=== FUNGSI DENGAN RETURN BERNAMA ===")
	pembagian := bagi(20, 10)
	fmt.Println("Hasilnya adalah : ", pembagian)

	fmt.Println("\n=== FUNGSI DI DALAM FUNGSI ===")
	//fungsi dalam fungsi
	f := func(namae string) {
    fmt.Println("Hai", namae)
	}
	f("ANDRAIMUT")
}