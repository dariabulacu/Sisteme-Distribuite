package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
)

type LamportClock struct{ counter int }

// incrementeaza contorul
func (l *LamportClock) Tick() {
	l.counter++
}
func (l *LamportClock) Send() {
	l.counter++
}
func (l *LamportClock) Receive(ts int) {
	l.counter = max(l.counter, ts) + 1
}

type Message struct{ sender, ts int }
type Event struct {
	process          int
	internal_counter int
	kind             string // "internal", "send", "recv"
}

// TODO: retuneaza true daca a precede b
func less(a, b Event) bool {
	if a.internal_counter < b.internal_counter {
		return true
	} else if a.internal_counter > b.internal_counter {
		return false
	} else {
		return a.process < b.process
	}
}

func proc(id int, sliceChan []chan Message, res [][]Event, _wg *sync.WaitGroup) {
	defer _wg.Done()
	//initialize the Lamport Clock with the timer at 0 per process
	c := &LamportClock{}
	//the next process in the ring
	nextId := (id + 1) % 3
	//keep a record of the events that are currently happening
	record := func(kind string) {
		res[id] = append(res[id], Event{id, c.counter, kind})
	}
	//log random internal events for the process[id] so that it can simulate the behaviour of a LamportClock
	//that way there is a discrepancy between the internal counter and the counter of the next process so it can
	//fix itself
	randInternal := func() {
		n := rand.Intn(3)
		for i := 0; i < n; i++ {
			c.Tick()
			record("internal")
		}
	}
	randInternal()
	//send a message to the next process with the id and the current counter
	c.Send()
	record("send")
	sliceChan[nextId] <- Message{id, c.counter}

	//receive messages from processes and record it with the correct ts
	recvMessage := <-sliceChan[id]
	c.Receive(recvMessage.ts)
	record("recv")
}

func main() {
	//using a slice of channels so that the problem can be generalized to an N unidirectional ring
	sliceChan := make([]chan Message, 3)
	for i := range sliceChan {
		//using buffered channels to avoid deadlock between processes p1->p2->...->pn->p1 awaiting
		sliceChan[i] = make(chan Message, 1)
	}
	//list of events for each process with each own slot in memory (resEvent[i])
	//so we can avoid race conditions for the read/write zone
	resEvent := make([][]Event, 3)
	wg := sync.WaitGroup{}
	for i := range 3 {
		//start all the processes concurently
		wg.Add(1)
		go proc(i, sliceChan, resEvent, &wg)
	}
	wg.Wait()
	//log all of the events that happened during the exec
	var allEvents []Event
	for i := 0; i < 3; i++ {
		allEvents = append(allEvents, resEvent[i]...)
	}
	sort.Slice(allEvents, func(a, b int) bool { return less(allEvents[a], allEvents[b]) })
	for _, e := range allEvents {
		fmt.Printf("Process %d, internal counter %d, type %s \n", e.process+1, e.internal_counter, e.kind)
	}
}
