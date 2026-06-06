package main
import "fmt"

func latihan4() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
		
		if i % 2 == 0 {
			fmt.Println("Genap")
		}
	}
}