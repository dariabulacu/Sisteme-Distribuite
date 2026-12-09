package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
)

type Message struct {
	src, dst int     //the node that pushes and the node that pulls
	t        string  // PUSH/PULL
	val      float64 //local value x of the sender at the moment of sending

}
type Node struct {
	id    int
	x     float64 //current value
	neigh []int
	inbox chan Message
}

func push(node *Node, nodes []*Node, neigh int, wg *sync.WaitGroup) {
	defer wg.Done()
	//push the value to the neighbor
	nodes[neigh].inbox <- Message{t: "PUSH", src: node.id, dst: neigh, val: node.x}
	//pull the value from the neighbor
	mess := <-node.inbox
	node.x = (mess.val + node.x) / 2
}

func pull(node *Node, nodes []*Node, wg *sync.WaitGroup) {
	defer wg.Done()
	mess := <-node.inbox
	//we reply with the old value so that the sum wouldnt change because of the already avg val
	nodes[mess.src].inbox <- Message{t: "PULL", src: node.id, dst: mess.src, val: node.x}
	node.x = (node.x + mess.val) / 2
}

func avg_gossip(values []float64, k int) []float64 {
	n := len(values)
	nodes := make([]*Node, n)
	//make a full graph topology
	for i := range n {
		neigh := []int{}
		for j := range n {
			if i != j {
				neigh = append(neigh, j)
			}
		}
		nodes[i] = &Node{id: i, x: values[i], neigh: neigh}
	}
	for t := 0; t < k; t++ {
		i := rand.Intn(n)
		//there s no such case in our scenario of a full topology of the node i to not have any neighbours so we skip this edge case
		//we choose a random neighbour of node i
		j := nodes[i].neigh[rand.Intn(len(nodes[i].neigh))]
		//in this iteration only i and j communicate so we open up a 1 capacity channel between them
		nodes[i].inbox = make(chan Message, 1)
		nodes[j].inbox = make(chan Message, 1)
		wg := sync.WaitGroup{}
		wg.Add(2)
		//we first do the push and then wait for the pull reply
		go push(nodes[i], nodes, j, &wg)
		//waits for the push and then replies with its old value, otherwise it would push back the already avg value
		//and there would be a discrepancy between the node values
		go pull(nodes[j], nodes, &wg)
		wg.Wait()
		fmt.Printf("Iteration %d, nodes %d and %d exchange values and converge to %.4f\n", t+1, i, j, nodes[i].x)
	}
	res := make([]float64, n)
	for i := range n {
		res[i] = nodes[i].x
	}
	return res
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)
	val := make([]float64, n)
	for i := range n {
		fmt.Scan(&val[i])
	}
	final_val := avg_gossip(val, k)
	com := true
	for i := 1; i < n; i++ {
		if math.Abs(final_val[i]-final_val[0]) > 1e-4 {
			com = false
			break
		}
	}
	if com {
		fmt.Printf("All the nodes converge to the same value %.4f\n", final_val[0])
	} else {
		fmt.Printf("The nodes did not reach the same value\n")
		for i := range n {
			fmt.Print(final_val[i], " ")
		}
		fmt.Println()
	}

}
