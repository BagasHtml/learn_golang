package main
import "fmt"

var (
	nama = "Bagas"
	umur = 20
)

func sapa(name string) {
	fmt.Println("halo" , name)
}

func main() {
	sapa("bagas")
	output()
	fmt.Println(nama, umur)
}