/*
 * @author Brayden Thistle
 * @version 1.0.0
 * @date 2025-10-07
 * @fileoverview this program solves a few simple equations aswell as calculates the radius of a sphere given the volume
 */

package main

import (
	"fmt"
	"math"
)


func main () {
	// calculates 17 -13
	fmt.Println((17 - 13))

		// calculates 18.75 + 19.21 + 3.68 - 12.99
	fmt.Println((18.75 + 19.21 + 3.68 - 12.99))

		// calculates 16 + 23 + 85 + 17 + 21
	fmt.Println((16 + 23 + 85 + 17 + 21))

 //describes the equation im solving
	fmt.Println("The volume of a sphere is 2345.87 cm3. The formula to calculate the Volume to the radius is R= cube root (3 * V / 4 * pi") 

	//calculates using the formula
	fmt.Println("R=" + fmt.Sprint(math.Cbrt((3 * 2345.87) / (4 * math.Pi))) + "cm")

	fmt.Println("\nDone")
}