package main

import (
	"fmt"
	"time"
)

func main() {
	r1 := make(chan string)
	r2 := make(chan string)
	go robot1(r1)
	go robot2(r2)
	select {
	case msj := <-r1:
		fmt.Println(msj)
	case msj := <-r2:
		fmt.Println(msj)
	case <-time.After(2000 * time.Millisecond):
		fmt.Println("Robotii sunt unresponsive ")
	}

}
func robot1(r1 chan<- string) {
	time.Sleep(1000 * time.Millisecond)
	r1 <- "robot1"
}

func robot2(r2 chan<- string) {
	time.Sleep(100 * time.Millisecond)
	r2 <- "robot2"
}
