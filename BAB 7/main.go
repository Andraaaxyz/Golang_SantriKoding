package main

import "fmt"

func main() {
	//if, else if, else
	fmt.Println("=== PERKONDISIAN IF ELSE IF ELSE ===")
	 nilai := 88
	 nama := "Andra"

	 if nilai >= 90 {
		fmt.Print(nama, " Mendapatkan Predikat A")
	 } else if nilai < 90 {
		fmt.Print(nama, " Mendapatkan Predikat B")
	 } else {
		fmt.Print(nama, " Mendapatkan Predikat C")
	 }

	//switch
	 fmt.Println("\n=== PERKONDISIAN SWITCH ===")

	switch {
	case nilai >= 100: 
		fmt.Println(nama, " Mendapatkan Predikat A")
	case nilai <= 90:
		fmt.Println(nama, " Mendapatkan Predikat B")
	case nilai <= 80:
		fmt.Println(nama, " Mendapatkan Predikat C")
	default:
		fmt.Println(nama, " Mendapatkan Predikat D")
}

	//perulangan for 
	fmt.Println("\n=== PERULANGAN FOR ===")
	for i:= 0; i < 7; i++ {
		fmt.Println("Nomor : ", i)
	}

	//perulangan for tanpa kondisi
	fmt.Println("\n=== PERULANGAN FOR TANPA KODISI (INFINITE LOOP) ===")
	for {
        fmt.Println("Halo, dunia!")
		break
    }

	//perulangan dengan range 
	buah := []string{"Apel", "Jeruk", "Mangga", "Pisang"}

    for index, value := range buah {
        fmt.Println(index, value)
    }
}