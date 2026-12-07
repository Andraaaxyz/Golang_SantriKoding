package main

import "fmt"

//fungsi untuk nilai yang tidak berubah
func nilaiTidakBerubah(x int) {
	x = 100
}

func nilaiBerubah(z *int) {
	*z = 100
}

func main() {
	// Mendeklarasi variabel dan pointer 
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai Angka : ", angka)
	fmt.Println("Alamat Angka : ", &angka)
	fmt.Println("Pointer ptr : ", ptr)

	// Mengakses nilai dari pointer
	fmt.Println("Nilai dari pointer : ", *ptr)

	//tanpa pointer(nilai tidak berubah)
	a := 10
	nilaiTidakBerubah(a)
	fmt.Println(a)

	//dengan pointer(nilai berubah)
	b := 10
	nilaiBerubah(&b)
	fmt.Println(b)

	//deklarasi dengan pointer default(New)
	angkaNew := new(int)
	*angkaNew = 50
	fmt.Println(*angkaNew)
}