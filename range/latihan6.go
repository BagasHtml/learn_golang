package main
import "fmt"

func latihanKeenam() {
	dataAngka := []int{1, 2, 3}

	for _, v := range dataAngka {
		dataAngka = v * 10
	}

	fmt.Print(dataAngka)
}