package main
 
import "fmt"

func main() {
	var count int
	var total float32
	for count != -1 {
		fmt.Print("Enter the value of item(-1 to stop): ")
		var value int
		fmt.Scanln(&value)
		if value == -1 {
			break
		}
		total += float32(value)
	}
	var bonus float32 = total * 0.09
	var totalPrice = 200 + bonus
	fmt.Printf("The total price is %f\n", totalPrice)
}
