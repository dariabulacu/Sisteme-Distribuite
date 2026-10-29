package main

import "fmt"

func mesaj(ch1 chan string) {
	ch1 <- "salut"
}

func main() {
	ch1 := make(chan string, 1)
	go mesaj(ch1)
	fmt.Println(<-ch1)
}
