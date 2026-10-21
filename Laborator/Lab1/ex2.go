package main

import "fmt"

func main() {
	var intArr [5]int = [5]int{4, 6, 7, 8, 5}
	for i := 0; i < 4; i++ {
		for j := i; j < 5; j++ {
			if intArr[i] > intArr[j] {
				aux := intArr[i]
				intArr[i] = intArr[j]
				intArr[j] = aux
			}
		}
	}
	for i := 0; i < 5; i++ {
		fmt.Printf(" Elementul %d : %d \n", i+1, intArr[i])
	}
}
