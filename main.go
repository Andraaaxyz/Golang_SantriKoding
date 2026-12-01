package main  //untuk mandeklarasi awal pogram

import "fmt"  //digunakan untuk import 	package berformat teks

func main() {  //awal eksekusi program
    fmt.Println("Hello, Dunia") //digunakan untuk mencetak teks ke layar



///////////////////////////////////////
//////////TIPE DATA GOLANG	///////////
//////////////////////////////////////
var nama string = "Andra Ahmad"
var umur int = 17
var tinggi float32 = 163.5
var aktif bool = true
var asalkota string = "Subang"


fmt.Println("Nama:", nama)
fmt.Println("Umur:", umur)
fmt.Println("Tinggi:", tinggi)
fmt.Println("Aktif:", aktif)
fmt.Println("Asal Kota:", asalkota)
fmt.Println("Hallo saya", nama, "umur saya", umur, "saya berasal dari", asalkota)
}