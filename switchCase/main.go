package main

import "fmt"

func main() {
	namaHari := ""

	switch(namaHari) {
		case "Senin":
			fmt.Print("Hari masuk")
		case "Minggu": 
			fmt.Print("Hari Libur")
		default:
			fmt.Print("Lau nyari apa mpruy")
	}
}