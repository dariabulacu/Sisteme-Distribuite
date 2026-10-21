package main

import "fmt"

func main() {
	var stringSlice []string = []string{"Laboratorul", "de", "sisteme", "distribuite"}
	lenSlice := len(stringSlice)
	for i := 0; i < lenSlice/2; i++ {
		aux := stringSlice[i]
		stringSlice[i] = stringSlice[lenSlice-i-1]
		stringSlice[lenSlice-i-1] = aux
	}
	for i := range stringSlice {
		fmt.Printf(stringSlice[i] + " ")
	}
}
