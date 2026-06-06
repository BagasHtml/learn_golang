package main
import "fmt"

func loop() {
	names := [3]string{
		"Bagas",
		"Agus",
		"Budi",
	}

	for i := 0; i < 3; i++ {
		fmt.Println(names[i])
	}
}