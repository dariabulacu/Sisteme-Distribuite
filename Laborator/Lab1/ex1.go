package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	var text string = scanner.Text()
	x, err := strconv.Atoi(text)
	err = scanner.Err()
	if err != nil {
		fmt.Println("Eroare la citire")
	}
	var ok bool = true
	if x < 2 {
		ok = false
	} else if x == 2 {
		ok = true
	} else {
		for i := 3; i*i < x; i += 2 {
			if x%i == 0 {
				ok = false
			}
		}
	}
	if ok == true {
		fmt.Println("Numarul este prim")
	} else {
		fmt.Printf("Numarul %d nu este prim ", x)
	}
}
