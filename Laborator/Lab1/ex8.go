package main

import "fmt"

func main() {
	var myMap map[string]int = map[string]int{
		"Ana Popescu":      1,
		"Mihai Ionescu":    2,
		"Bogdan Radu":      1,
		"Elena Dumitrescu": 3,
		"Cristian Vasile":  2,
		"Ioana Enache":     1,
	}
	var deptMap map[int][]string = make(map[int][]string)
	for nume, dept := range myMap {
		deptMap[dept] = append(deptMap[dept], nume)
	}

	for i := range deptMap {
		fmt.Printf("Departamentul %v: %v \n", i, deptMap[i])
	}
}
