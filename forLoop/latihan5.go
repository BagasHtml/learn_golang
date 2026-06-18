package main
import "fmt"

func latihanKelima() {
	for i := 1; i < 10; i++ {
		if i == 5 {
			continue
		}

		fmt.Println(i)
	}
}