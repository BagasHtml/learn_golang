package main
import "fmt"

func latihanKelima() {
	angka := []int{1, 2, 3, 4}

	for _, v := range angka {
		fmt.Println(v * 2)
	}
}