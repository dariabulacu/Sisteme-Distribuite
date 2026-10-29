package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Stocheaza deviatia fata de timpul real
type Clock struct{ offset time.Duration }

func (c *Clock) Now() time.Time { return time.Now().Add(c.offset) }

// TODO:
// Calculeaza decalajul theta si round -trip -ul delta
func estimate(t1, t2, t3, t4 time.Time) (theta, delta time.Duration) {
	//valoarea cu care clientul tb sa si adjusteze propriul ceas pentru sincronizare
	theta = (t2.Sub(t1) + t3.Sub(t4)) / 2
	//round-trip delay
	delta = t4.Sub(t1) - t3.Sub(t2)
	return theta, delta
}
func measure(c_clock, s_clock *Clock) (theta, delta time.Duration) {
	// Request
	t1 := c_clock.Now()
	time.Sleep(3*time.Millisecond + time.Duration(rand.Intn(10))*time.
		Millisecond)
	t2 := s_clock.Now()
	// Procesare intre 5 si 20 ms
	time.Sleep(5*time.Millisecond + time.Duration(rand.Intn(20))*time.
		Millisecond)
	t3 := s_clock.Now()
	// Response
	time.Sleep(3*time.Millisecond + time.Duration(rand.Intn(10))*time.
		Millisecond)
	t4 := c_clock.Now()
	return estimate(t1, t2, t3, t4)
}

func main() {
	client := &Clock{offset: 400 * time.Millisecond}
	server := &Clock{offset: 0}
	theta, delta := measure(client, server)
	fmt.Println("Estimated theta ", theta)
	fmt.Println("Estimated delta ", delta)
	client.offset += theta
	newOff := client.offset - server.offset
	fmt.Println("New offset ", newOff)
	minDelta := delta
	minTheta := theta
	for i := 1; i <= 10; i++ {
		client := &Clock{offset: 600 * time.Millisecond}
		theta, delta := measure(client, server)
		if minDelta > delta {
			minDelta = delta
			minTheta = theta
		}
		fmt.Printf("Theta and delta %d: %v | %v \n", i, theta, delta)
	}
	fmt.Println("Smallest theta ", minTheta)
	fmt.Println("Smallest delta ", minDelta)
}
