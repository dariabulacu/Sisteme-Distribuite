package main

import "fmt"

func mesaj(ch chan string) {
	ch <- "Hello,"
	ch <- "world!"
	close(ch)
}

func main() {
	ch := make(chan string, 2)
	go mesaj(ch)
	//nu se poate evalua care dinte goroutines ajunge prima la instructiunea de citire din canal
	//scenariu 1 : se poate umple buffered channel cu mesaje iar apoi sa se ajunga la for
	//scenariu 2 : se ajunge la for, se blocheaza goroutine main se asteapta executia gr mesaj samd
	for c := range ch {
		fmt.Print(c, " ")
	}
}
