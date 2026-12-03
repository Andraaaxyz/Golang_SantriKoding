package main

import "fmt"

// variabel diluar fungsi
var version = "1.0.1"

func main() {
	//deklarasi dengan var
	var nama string = "Andraahmad"
	var umur int = 17

	fmt.Println("Nama : ", nama)
	fmt.Println("Umur : ", umur)

	//deklarasi tanpa nilai
	var status bool

	fmt.Println("Status : ", status)

	//deklarasi dengan type inference
	var jurusan = "RPL"

	fmt.Println("Jurusan : ", jurusan)

	//short declaration
	sekolah := "SMKN 2 Subang"  //menggunakan :=
	nilai := 100 //menggunakan :=

	fmt.Println("Asal Sekolah : ", sekolah)
	fmt.Println("Akreditas : ", nilai)

	//multiple declaration
	var a, b, c int = 10, 20, 30
	fmt.Println("Scor : ", a)
	fmt.Println("Scor : ", b)
	fmt.Println("Scor : ", c)

	x, y, z := "A", "B", "C"
	fmt.Println("Akreditas : ", x)
	fmt.Println("Akreditas : ", y)
	fmt.Println("Akreditas : ", z)

	//mengganti nilai variabel
	var grades int = 90
	grades = 80
	fmt.Println("Grades : ", grades)

	//deklarasi variabel diluar
	fmt.Print("Versi : ", version)
}