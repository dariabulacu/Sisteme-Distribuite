package main

import "fmt"

func main() {
	//ex 3 slice-uri
	//slice-ul functioneaza asemenea clasei vector din c++ cu dimensiune crescanda dinamic

	//o prima declarare
	//var intSlice []int = []int{2, 3, 4, 5, 6}

	//o a doua declarare
	var intSlice []int = make([]int, 0, 5)
	var intArray [5]int = [5]int{0, 1, 2, 3, 4}
	for i := 0; i < 5; i++ {
		if intArray[i]%2 == 0 {
			intSlice = append(intSlice, intArray[i])
		}
	}
	for i := range intSlice {
		fmt.Println(intSlice[i])
	}
}
