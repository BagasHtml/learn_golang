package main

import "fmt"

func latihamTujuh() {
	dataBuah := []string{
		"Apel",
		"Mangga",
		"Nanas",
		"Anggur",
	}

	for _, value := range dataBuah {
		fmt.Println("Ini adalah buah:", value)
	}
}