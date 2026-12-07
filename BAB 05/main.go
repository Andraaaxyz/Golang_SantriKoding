package main

import "fmt"

func main() {
//deklarasi konstata
	const nama string = "Andra Ahmad Syaidin"
	const jk string = "Laki-Laki"

	fmt.Println("Nama : ", nama)
	fmt.Println("Jenis Kelamin", jk)

//konstanta tanpa tipe
	const umur = 17
	fmt.Println("Umur : ", umur)

//konstanta bertipe
	const angka int = 10
	fmt.Println("Angka : ", angka)

//grup konstanta
	const (
    satu = 1
    dua  = 2
    tiga = 3
	)

	fmt.Println("Satu :", satu)
	fmt.Println("Dua :", dua)
	fmt.Println("Tiga :", tiga)


//deklarasi dengan iota
	const (
    A = iota // 0
    B        // 1
    C        // 2
)
	fmt.Println("Nilai A :", A)
	fmt.Println("Nilai B :", B)
	fmt.Println("Nilai C :", C)

}