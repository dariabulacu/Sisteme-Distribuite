package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan string, 1)
	var msj string
	wg := sync.WaitGroup{}
	wg.Add(2)
	go gr_send(ch, &wg)
	go gr_rec(ch, &msj, &wg)
	wg.Wait()
	fmt.Println(msj)
}

func gr_send(ch chan<- string, _wg *sync.WaitGroup) {
	defer _wg.Done()
	ch <- "salut"
}

func gr_rec(ch <-chan string, msj *string, _wg *sync.WaitGroup) {
	defer _wg.Done()
	*msj = <-ch
}
