package main
import "fmt"

func latihanKetiga() {
	bahasaPemrograman := []string {
		"Java",
		"PHP",
		"Go",
		"Rust",
	}

	for i := range bahasaPemrograman {
		fmt.Println(i)
	}
}