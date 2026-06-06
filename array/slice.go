package main
import "fmt"

func slice() {
	user := []string{
		"Bagas",
		"Budi",
		"Andi",
	}

	for i := 0; i < 3; i++ {
		fmt.Println(user[i])
	}
}