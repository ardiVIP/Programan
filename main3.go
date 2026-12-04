package main

import "fmt"

func main() {
	var usia int = 25
	var tinggi float32 = 175.5

	var nama string = "Amomay"
	pesan := `Halo,
	Ini adalah teks
	dengan banyak baris.`

	var aktif bool = true
	Nama := "Belajar Golang"
	umur := 20
	lulus := true

	var angka int = 0177
	fmt.Println(angka)

	var x int = 10
	var y float64 = float64(x)

	fmt.Println("Usia", usia)
	fmt.Println("Tinggi Badan", tinggi)
	fmt.Println("Nama", nama)
	fmt.Println("Pesan", pesan)

	fmt.Println("Aktif", aktif)
	fmt.Println("Nama", Nama)
	fmt.Println("Umur", umur)
	fmt.Println("Lulus", lulus)

	fmt.Println(x)
	fmt.Println(y)
}
