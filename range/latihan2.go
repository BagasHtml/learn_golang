package main
import "fmt"

func latihanKedua() {
	bahasaPemrograman := []string {
		"Java",
		"PHP",
		"Go",
	}

	for i, v := range bahasaPemrograman {
		fmt.Println(i, v)
	}
}