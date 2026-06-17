package main
import "fmt"

func latihanKeenam() {
	dataAngka := []int{1, 2, 3}

	for i, v := range dataAngka {
		dataAngka[i] = v * 10
	}

	fmt.Print(dataAngka)
}