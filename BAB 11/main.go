package main

import "fmt"

//fungsi pointer ke struct diluar fungsi main
	func ubahUmur(m *taruna) {
		m.Umur = 25
	}

	//membuat struktur diluar fungsi main
	type taruna struct {
		Nama  string
		Umur  int
		Aktif bool 
	}

func main() {
	
	fmt.Println("=== MEMBUAT VARIABEL DARI STRUKTUR ===")
	//membuat variabel dari struktur
	var taruna1 taruna
		taruna1.Nama = "Andra Ahmad"
		taruna1.Umur = 17
		taruna1.Aktif = true
	
	//mengakses struktur 
	fmt.Println(taruna1)

	fmt.Println("\n=== STRUKTUR LITERAL(LANGSUNG ISI) ===")
	//struct literal (langsung isi)
	taruna2 := taruna{
		Nama: "Dika Anggara",
		Umur: 18,
		Aktif: false,
	}
	fmt.Println(taruna2)

	type alamat struct {
		Kota string
		Jalan string
	}

	type taruni struct {
		Nama string
		Alamat alamat
	}

	taruni1 := taruni{
		Nama: "Su Jeong",
		Alamat: alamat{
			Kota: "Subang",
			Jalan: "Jl. Pramuka",
		},
	}
	fmt.Println(taruni1.Alamat.Kota)

	fmt.Println("\n=== POINTER KE STRUKTUR ===")

	//Pointer ke struct
		m := taruna{Nama: "Andra Ahmad", Umur: 17}
		ubahUmur(&m)
		fmt.Println(m.Umur)
	
}