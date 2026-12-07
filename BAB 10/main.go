package main

import "fmt"

func main() {
	//Array
	fmt.Println("=== MEMBUAT ARRAY DAN MENGAKSESNYA ===")
	angkaArray := [3]int{10, 20, 30}

	fmt.Println(angkaArray)  //mengakses semua data
	fmt.Println(angkaArray[2]) //mengakses salah satu data

	//Slice
	fmt.Println("=== MEMBUAT SLICE DAN MENGAKSESNYA ===")
	angkaSlice := []int{5, 25, 45, 65}
	
	fmt.Println(angkaSlice) // mengakses slice

	//menambahkan data pada slice
	angkaSliceTambah := append(angkaSlice, 85)
	fmt.Println(angkaSliceTambah)

	//membuat slice dari array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]
	fmt.Println(slice)

	//Map
	fmt.Println("=== MEMBUAT MAP DAN MENGAKSESNYA ===")
	nilaiMap := map[string]int{
		"Andra": 17,
		"Ahmad": 18,
	}
	fmt.Println(nilaiMap) // Mengakses map
	//menambahkan data pada map
	nilaiMap["Syaidin"] = 19
	//menghapus data pada map
	delete(nilaiMap, "Ahmad")
}