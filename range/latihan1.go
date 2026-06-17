package main
import "fmt"

func latihanPertama() {
	programmingLanguage := []string{
		"Go",
		"Rust",
		"Python",
	}

	for _, v := range programmingLanguage {
		fmt.Println(v)
	}
}