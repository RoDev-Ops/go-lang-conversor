package main
import "fmt"

func main() {
    var graus int32
	fmt.Print("Digite a temperatura em graus Kelvin: ")
	fmt.Scan(&graus)
	celsius := graus - 273
	fmt.Printf("A temperatura em graus Celsius é: %d\n", celsius)
}