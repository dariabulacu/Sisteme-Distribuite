package main

import "fmt"

func main() {
	ch := make(chan string)
	go procesare(ch)
	//main asteapta sa primeasca mesajul din channel si se deblocheaza doar in mom in care s-a facut send din goroutine procesare
	msj := <-ch
	fmt.Printf("Subrutina s-a finalizat cu succes (%s)", msj)
}

func procesare(ch chan string) {
	ch <- "done"
}
