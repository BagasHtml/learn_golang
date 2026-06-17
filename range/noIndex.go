package main
import "fmt"

func noIndex() {
	buah := []string{
		"nanas",
		"apel",
		"mangga",
	}

	for _, v := range buah {
		fmt.Println(v)
	}
}