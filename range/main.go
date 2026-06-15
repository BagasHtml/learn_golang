package main
import "fmt"

func main() {
	data := []string{
		"Bagas",
		"Agus",
		"Budi",
	}

	for i, v := range data {
		fmt.Println(i, v)
	}
}