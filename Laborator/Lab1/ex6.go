package main

import "fmt"

func main() {
	var myMap map[string]int = map[string]int{
		"Andrei": 190,
		"Maria":  165,
		"Ion":    182,
		"Elena":  172,
		"George": 178,
		"Ana":    165,
	}
	var name []string = []string{}
	var height []int = []int{}
	for n, h := range myMap {
		name = append(name, n)
		height = append(height, h)
	}
	for i := 0; i < len(height)-1; i++ {
		for j := i + 1; j < len(height); j++ {
			if height[i] < height[j] {
				aux := height[i]
				height[i] = height[j]
				height[j] = aux
				aux1 := name[i]
				name[i] = name[j]
				name[j] = aux1
			}
		}
	}
	for n := range name {
		fmt.Println(name[n], myMap[name[n]])
	}
}
