package main

import "fmt"

func ubah(x int) {
	x = 100
}

func uba(x *int) {
	*x = 100
}

func main() {

	a := 10
	ubah(a)
	fmt.Println(a) // Tetap 10

	b := 10
	uba(&b)
	fmt.Println(b) // Jadi 100

	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	fmt.Println("Nilai melalui pointer:", *ptr)

	ang := new(int)
	*ang = 50
	fmt.Println(*ang) // Output: 50

}
