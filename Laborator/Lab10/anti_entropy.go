package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type Message struct {
	dst, src int
}
type Node struct {
	id    int
	state string
	neigh []int
	inbox chan Message
}

func push(node *Node, nodes []*Node, infected bool, sent []int, wg *sync.WaitGroup) {
	defer wg.Done()
	//if it's not infected or has no neighbors then there s nothing we can do
	if !infected || len(node.neigh) == 0 {
		return
	}
	//we select the random neighbor that we want to infect and send them a mess
	j := node.neigh[rand.Intn(len(node.neigh))]
	nodes[j].inbox <- Message{src: node.id, dst: j}
	sent[node.id] = 1
}
func receive(node *Node, nowInfected []bool, wg *sync.WaitGroup) {
	defer wg.Done()
	//if the node received a message then it's clear that it becomes infected. the for range remains because we need
	//to empty the inbox
	if len(node.inbox) > 0 {
		for range node.inbox {
			nowInfected[node.id] = true
		}
	}
}
func antiEntropy(nodes []*Node) (int, int) {
	n := len(nodes)
	inf := 1
	t, mess := 0, 0
	for inf < n {
		t++
		//only the infected nodes from the previous round can send the value in this round
		infected := make([]bool, n)
		for i := range n {
			if nodes[i].state == "I" {
				infected[i] = true
			}
			//we dont know how many messages it's going to receive from its neighbors so we make the chan capacity n so it wont block
			nodes[i].inbox = make(chan Message, n)
		}
		//we count the sent messages for each node in its own goroutine
		sent := make([]int, n)
		wg := sync.WaitGroup{}
		for i := range n {
			wg.Add(1)
			go push(nodes[i], nodes, infected[i], sent, &wg)
		}
		wg.Wait()
		//we need to close all the channels because not all the channels have messages and they remain opened
		for i := range n {
			close(nodes[i].inbox)
		}
		nowInfected := make([]bool, n)
		for i := range n {
			wg.Add(1)
			go receive(nodes[i], nowInfected, &wg)
		}
		wg.Wait()
		for i := range n {
			mess += sent[i]
			//because also the infected nodes can send a push we count only the ones that were not previously infected
			if nowInfected[i] && nodes[i].state == "S" {
				nodes[i].state = "I"
				inf++
			}
		}
	}
	return t, mess
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)
	adj := make([][]int, n)
	for range m {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	nodes := make([]*Node, n)
	for i := range n {
		nodes[i] = &Node{id: i, state: "S", neigh: adj[i]}
	}
	nodes[s].state = "I"
	t, mess := antiEntropy(nodes)
	fmt.Printf("The infection ended in %d iterations with %d messages sent", t, mess)
}
