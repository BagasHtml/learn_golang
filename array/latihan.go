package main
import "fmt"

func latihan() {
	names := []string{
		"Bagas",
		"Budi",
	}

	names = append(names, "Andi")

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}
}