package main

import "fmt"

type taruna struct { //membuat cetakan data
	Nama string
	Umur int
	Kelas int
	Jurusan string
}

//Method Sederhana(Perkenalan)
func (t taruna) Jikoshoukai() {
	fmt.Printf("Ohayouu, Watashi wa %s desu, kelas %d %s\n", t.Nama, t.Kelas, t.Jurusan)
}

//Method dengan Return Value
func (t taruna) TahunLahir(tahunSekarang int) int {
    return tahunSekarang - t.Umur
}
//Method dengan Value Receiver
func (t taruna) UbahNamaBaru(nama string) {
	t.Nama = nama
}

//Method dengan Pointer Receiver
func (t *taruna) UbahNama(nama string) {
    t.Nama = nama
}

func main() {
	fmt.Println("=== PENGGUNAAN METHOD SEDERHANA ===")
	nanuna := taruna{Nama: "Andra", Kelas: 12, Jurusan: "RPL", Umur: 17} 
	nanuna.Jikoshoukai()

	fmt.Println("\n=== PENGGUNAAN METHOD DENGAN RETURN VALUE ===")
	tahunLahir := nanuna.TahunLahir(2026)
	fmt.Println("Perkiraan tahun lahir:", tahunLahir)

	fmt.Println("\n=== PENGGUNAAN METHOD DENGAN VALUE RECEIVER  ===")
	nanuna.UbahNamaBaru("Keymal")
	fmt.Println("Nama sesudah diubah : ", nanuna.Nama)

	fmt.Println("\n=== PENGGUNAAN METHOD DENGAN POINTER RECEIVER  ===")
	nanuna.UbahNama("Keymal")
	fmt.Println("Nama sesudah diubah : ", nanuna.Nama)

}