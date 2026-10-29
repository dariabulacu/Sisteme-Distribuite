package main

import (
	"fmt"
	"sync"
	"time"
)

type Punct struct{ x, y int }

func main() {
	r1 := make(chan Punct)
	r2 := make(chan Punct)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go r1_traseu(r1, r2, &wg)
	go r2_traseu(r2, r1, &wg)
	wg.Wait()
	fmt.Println("Cei doi roboti si au terminat de parcurs traseele.")
}

func r1_traseu(sender chan<- Punct, recv <-chan Punct, _wg *sync.WaitGroup) {
	defer _wg.Done()
	var traseu [10][10]int
	listener := make(chan struct{})
	go func() {
		defer close(listener)
		for poz := range recv {
			fmt.Printf("Robotul R1 a primit pozitia %v de la robotul R2 \n", poz)
		}
		fmt.Println("R1: R2 si-a terminat de parcurs traseul")
	}()
	for i := range traseu {
		for j := range traseu {
			time.Sleep(20 * time.Millisecond)
			if (i+j)%5 == 0 {
				sender <- Punct{x: i, y: j}
			}
		}
	}
	close(sender)
	<-listener
	fmt.Println("R1 si-a terminat de parcurs traseul")
}

func r2_traseu(sender chan<- Punct, recv <-chan Punct, _wg *sync.WaitGroup) {
	defer _wg.Done()
	var traseu [10][10]int
	listener := make(chan struct{})
	go func() {
		defer close(listener)
		for poz := range recv {
			fmt.Printf("Robotul R2 a primit pozitia %v de la robotul R2 \n", poz)
		}
		fmt.Println("R2: R1 si-a terminat de parcurs traseul")
	}()
	for i := range traseu {
		for j := range traseu {
			time.Sleep(20 * time.Millisecond)
			if (i+j)%5 == 0 {
				sender <- Punct{x: i, y: j}
			}
		}
	}
	close(sender)
	<-listener
	fmt.Println("R2 si-a terminat de parcurs traseul")
}
