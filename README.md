# Belajar Golang Dasar

Repository ini berisi kumpulan contoh kode pembelajaran **Golang (Go)** dasar yang disusun per bab. Setiap folder `BAB xx` berisi satu file `main.go` yang mendemonstrasikan satu topik tertentu, mulai dari program pertama (`Hello, World`) hingga konsep seperti struct, method, dan interface.

## Prasyarat

- [Go](https://go.dev/) versi 1.27.4 atau yang lebih baru
- Module: `golang-dasar` (lihat `go.mod`)
- Editor teks / IDE (opsional), misalnya VS Code

## Struktur Project

```
belajar-golang/
├── BAB 01/          # Program pertama (Hello, Dunia)
├── BAB 02/          # Program pertama (pengulangan dasar)
├── BAB 03/          # Tipe data
├── BAB 04/          # Variabel
├── BAB 05/          # Konstanta dan iota
├── BAB 06/          # Operator
├── BAB 07/          # Percabangan dan perulangan
├── BAB 08/          # Fungsi
├── BAB 09/          # Pointer
├── BAB 10/          # Array, slice, dan map
├── BAB 11/          # Struct
├── BAB 12/          # Method
├── BAB 13/          # Interface
├── go.mod
└── README.md
```

## Daftar Materi

| Bab | Topik | Materi yang Dipelajari |
|-----|-------|------------------------|
| BAB 01 | Program Pertama | Struktur dasar program Go: `package main`, `import "fmt"`, dan fungsi `main()` dengan `fmt.Println` |
| BAB 02 | Program Pertama | Mengulang program dasar `Hello, Dunia` sebagai pondasi awal |
| BAB 03 | Tipe Data | `string`, `int`, `float32`, `bool` dan penggunaannya dengan `var` |
| BAB 04 | Variabel | Deklarasi `var`, tanpa nilai, *type inference*, short declaration `:=`, deklarasi ganda, mengubah nilai, dan variabel global |
| BAB 05 | Konstanta | `const` bertipe dan tanpa tipe, grup konstanta, serta `iota` |
| BAB 06 | Operator | Operator aritmatika (`+ - * / %`), perbandingan (`== != < > <= >=`), dan logika (`&& \|\| !`) |
| BAB 07 | Percabangan & Perulangan | `if / else if / else`, `switch`, perulangan `for`, `for` tanpa kondisi, dan `for ... range` |
| BAB 08 | Fungsi | Fungsi tanpa parameter, dengan parameter, return value, multiple return, return bernama, dan fungsi anonim |
| BAB 09 | Pointer | Alamat memori (`&`), dereferensi (`*`), pointer sebagai parameter, dan `new()` |
| BAB 10 | Array, Slice, Map | Membuat dan mengakses array, slice, `append`, slice dari array, serta `map` (tambah dan hapus data) |
| BAB 11 | Struct | Deklarasi `type struct`, struct literal, nested struct, dan pointer ke struct |
| BAB 12 | Method | Method dengan *value receiver*, *pointer receiver*, parameter, dan return value |
| BAB 13 | Interface | Membuat interface, implementing method pada struct, interface kosong (`interface{}`), dan polymorphisme sederhana |

## Cara Menjalankan

Setiap bab berdiri sendiri dengan fungsi `main()`-nya masing-masing, sehingga dijalankan satu per satu.

Masuk ke folder bab yang ingin dipelajari, lalu jalankan:

```powershell
cd "BAB 01"
go run main.go
```

Atau langsung dari folder root tanpa berpindah direktori:

```powershell
go run "BAB 01/main.go"
```

Contoh untuk bab lain:

```powershell
go run "BAB 10/main.go"
```

Untuk menghasilkan file executable:

```powershell
go build -o belajar.exe "BAB 01/main.go"
```

## Catatan

- Karena setiap folder memiliki `package main` dan fungsi `main()` sendiri, project ini tidak dijalankan sebagai satu kesatuan, melainkan per file/bab.
- File executable hasil build sudah diabaikan oleh `.gitignore` (`*.exe`, `bin/`, `dist/`).
- Urutan bab disarankan dari BAB 01 sampai BAB 13 agar pemahaman bertahap.

## Lisensi

Proyek ini dibuat untuk keperluan pembelajaran dan bebas digunakan sebagai referensi belajar Golang.
