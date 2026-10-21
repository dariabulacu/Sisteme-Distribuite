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
	n, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println(err)
	}
	scanner.Scan()
	s, err1 := strconv.Atoi(scanner.Text())
	if err1 != nil {
		fmt.Println(err1)
	}
	numbers := make([]int, n)
	myPair := make(map[int]int)

	for i := 0; i < n; i++ {
		scanner.Scan()
		nr, err2 := strconv.Atoi(scanner.Text())
		if err2 != nil {
			fmt.Println(err2)
		}
		numbers[i] = nr
		myPair[nr] = i
	}
	for i := range numbers {
		b := s - numbers[i]
		j, ok := myPair[b]
		if ok && i < j {
			fmt.Println(i, j)
		}
	}
}
