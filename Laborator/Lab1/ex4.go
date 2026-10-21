package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var floatSlice []float32 = []float32{1.2, 2.4, 3.5, 4.8, 5.3, 5.7, 6.7}
	fmt.Printf("Introduceti indexul in intervalul [0, %v].\n", len(floatSlice)-1)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	text := scanner.Text()
	index, err := strconv.Atoi(text)
	if err != nil {
		fmt.Println("Eroare la citire")
	}
	//for i := index; i < len(floatSlice)-1; i++ {
	//	floatSlice[i] = floatSlice[i+1]
	//}
	//floatSlice = slices.Delete(floatSlice, len(floatSlice)-1, len(floatSlice))
	floatSlice = append(floatSlice[0:index], floatSlice[index+1:]...)
	for i := range floatSlice {
		fmt.Printf("Index %v : %v \n", i, floatSlice[i])
	}
}
