package main

import "fmt"

func main() {
	angka := []int{10, 20, 30}

	fmt.Println(angka[1]) // Output: 20
	fmt.Println(angka[0]) // Output: 10

	angka = append(angka, 40)
	fmt.Println(angka)

	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]  // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println(slice) // [2 3 4]

	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}
	delete(nilai, "Budi")

	fmt.Println(nilai["Andi"]) // Output: 90

	val, ok := nilai["Dina"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}

}
