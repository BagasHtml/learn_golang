package main

import "fmt"

func jumlah(a int, b int) (int) {
	return a + b
}

func bagi(a int, b int) (int int) {
	return a / b;
}

func output() {
	hasil := jumlah(5, 6)
	bagi := bagi(4, 4)

	fmt.Println(bagi)
	fmt.Println(hasil)
}