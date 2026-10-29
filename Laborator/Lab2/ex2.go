package main

import (
	"fmt"
	"sync"
)

func main() {
	ch1 := make(chan string, 1)
	wg := sync.WaitGroup{}
	ch1 <- "salut"
	wg.Add(1)
	go mesaj(ch1, &wg)
	wg.Wait()
}

func mesaj(ch1 chan string, _wg *sync.WaitGroup) {
	fmt.Println(<-ch1)
	_wg.Done()
}
