package main
import "fmt"

func loopSlice() {
	names := []string{
		"Bagas",
		"Budi",
		"Andi",
	}

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}
}