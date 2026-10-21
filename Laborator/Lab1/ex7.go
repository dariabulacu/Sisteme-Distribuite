package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("file.txt")
	if err != nil {
		fmt.Println("Eroare la deschiderea fisierului ", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var sir string = ""
	for scanner.Scan() {
		sir = sir + scanner.Text()
		//din documentatia go am
		// stringSlice = strings.Split(scanner.Text(), " ")
		//dar ig ca nu am cum sa o fac decat daca segmentez eu automat cuvintele????
		//de unde stiu daca am un slice intr un fisier bruh
	}
	err = scanner.Err()
	if err != nil {
		fmt.Println("Eroare la citire ", err)
	}
	stringSlice := make([]string, 0)
	fmt.Println(sir)
	var cuvant string
	for i := range sir {
		if string(sir[i]) != " " {
			cuvant = cuvant + string(sir[i])
		} else if string(sir[i]) != "" {
			stringSlice = append(stringSlice, cuvant)
			cuvant = ""
		}
	}
	var myMap map[string]int = make(map[string]int)
	for w := range stringSlice {
		myMap[stringSlice[w]]++
	}
	for w, c := range myMap {
		fmt.Printf("Cuvant %s si nr aparitii %v \n", w, c)
	}
}
