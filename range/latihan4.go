package main

import "fmt"

func latihanKeempat() {
	nama := "Bagas"

	for i, v := range nama {
		fmt.Printf("%d %c\n", i,v)
	}
}