package main
import "fmt"

func latihanKeenam() {
	angka := []int{1, 2, 3}

	for i := range angka {
		angka[i] = angka[i] * 10
	}

	fmt.Print("[")
	for _, v := range angka {
		fmt.Print(" ", v)
	}
	fmt.Print("]")
}