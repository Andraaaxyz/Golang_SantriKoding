package main

import "fmt"

//Membuat interface
type BisaBerjalan interface {
    Jalan()
}

//Membuat Struct
type Manusia struct {  //Manusia
    Nama string
}

type Robot struct {   //Robot
    Kode string
}

//Membuat method jalan
func (m Manusia) Jalan() {
    fmt.Println(m.Nama, "sedang membaca buku")
}

func (r Robot) Jalan() {
    fmt.Println("Robot", r.Kode, "ikut membaca buku")
}

//Menggunakan Interface
func Gerakkan(b BisaBerjalan) {
    b.Jalan()
}

//membuat Interface kosongan
func CetakData(data interface{}) {
    fmt.Println(data)
}

func main() {
    m := Manusia{Nama: "Andraa"}
    r := Robot{Kode: "TREX-009"}

    Gerakkan(m)
    Gerakkan(r)
}


