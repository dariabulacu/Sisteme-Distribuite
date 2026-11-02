package main

import (
	"fmt"
	"sync"
)

type Msg struct {
	Value int
	Done  bool // liderul anunta ca a fost ales
}

// realizeaza operatiile interne nodului
func node(id int, in <-chan Msg, out chan<- Msg, isLeader *bool, wg *sync.WaitGroup) {
	defer wg.Done()
	//maxId that the current node knows
	maxId := id
	//send our info to the other nodes
	out <- Msg{Value: id, Done: *isLeader}
	//while there are messages that have been passed through
	for {
		m := <-in
		//if the leader has been elected, and it's not the current node
		//pass the msj forward or stop the broadcast
		if m.Done {
			if !*isLeader {
				out <- m
			}
			return
		}
		//if the nodes id came back it means that it's the max one a
		if m.Value == id {
			*isLeader = true
			//pass the msj to everyone else
			out <- Msg{Value: id, Done: true}
		} else if m.Value > maxId {
			//flood it forward to the other nodes
			maxId = m.Value
			out <- m
		}
	}
}

// returneaza id -ul liderului
func RingFlooding(ids []int) int {
	n := len(ids)
	wg := sync.WaitGroup{}
	sliceChan := make([]chan Msg, n)
	for i := range n {
		sliceChan[i] = make(chan Msg, n+1)
	}
	//account of the status of the current node i
	leaders := make([]bool, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go node(ids[i], sliceChan[i], sliceChan[(i+1)%n], &leaders[i], &wg)
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		if leaders[i] {
			return ids[i]
		}
	}
	return -1
}

func main() {
	leader_id := RingFlooding([]int{3, 7, 100, 10, 23})
	fmt.Printf("Elected leader id is %d", leader_id)
}
