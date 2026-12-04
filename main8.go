package main

import "fmt"

func main() {
	sapa()
	halo("Teman-Teman")
	tambah(23, 32)
	hasil := kali(32, 33)
	fmt.Println("Hasil perkalian:", hasil)
	Jumlah, perkalian := hitung(32, 34)
	fmt.Println("Jumlah:", Jumlah)
	fmt.Println("Perkalian:", perkalian)
	hasilBagi := bagi(35, 7)
	fmt.Println("Hasil perbagian:", hasilBagi)

	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")

}
func sapa() {
	fmt.Println("Halo dari ardi buat kamu!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}
