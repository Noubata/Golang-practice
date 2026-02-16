package main

import "fmt"

func main(){

	var miles int
	var gallons int
	var totalGallons int
	var totalMiles int
	var count int
	var milesPerGallon float32
	var combinedMilesPerGallon float32
	for count != -1{
		fmt.Print("Enter miles driven : ");
		fmt.Scanln(&miles)

		fmt.Println("Enter the gallons used: ")
		fmt.Scanln(&gallons)

		if miles == -1 || gallons == -1 {
			break
		}else {
			totalGallons += gallons
			totalMiles += miles
			milesPerGallon = float32(miles) / float32(gallons)
			combinedMilesPerGallon = float32(totalMiles) / float32(totalGallons)
		}
	}
	fmt.Printf("Miles per gallon for this tank: %f\n", milesPerGallon)
	fmt.Printf("Combined miles per gallon: %f\n", combinedMilesPerGallon)

}