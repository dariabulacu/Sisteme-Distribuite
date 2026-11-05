package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func proc(id int, node []float64, outChans []chan float64, inChans []chan float64, it int, wg *sync.WaitGroup) {
	defer wg.Done()

	//send current value to the other nodes for individual computation
	for _, out := range outChans {
		out <- node[id]
	}
	//process the current nodes vote value  based on the neighboring values
	s := node[id]
	for _, in := range inChans {
		s += <-in
	}
	//update the current nodes value by using the average formula
	node[id] = s / float64(len(inChans)+1)
}

func flood(vals []float64, adj [][]int, it int) []float64 {
	n := len(vals)
	//for each edge we make a channel the node can write into and a channel
	//the neighbor can read from
	outChans := make([][]chan float64, n)
	inChans := make([][]chan float64, n)
	for node := 0; node < n; node++ {
		for _, neigh := range adj[node] {
			ch := make(chan float64, 1)
			outChans[node] = append(outChans[node], ch)
			inChans[neigh] = append(inChans[neigh], ch)
		}
	}
	nodeState := make([]float64, n)
	//make a copy for the nodes current states that are going to be modified
	copy(nodeState, vals)
	for iteration := 0; iteration < it; iteration++ {
		wg := sync.WaitGroup{}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go proc(i, nodeState, outChans[i], inChans[i], it, &wg)
		}
		wg.Wait()
		mini, maxi := nodeState[0], nodeState[0]
		for _, v := range vals {
			if v < mini {
				mini = v
			}
			if v > maxi {
				maxi = v
			}
		}
		if maxi-mini < 1e-9 {
			fmt.Println("Consensus has been reached")
			break
		}
	}
	return nodeState
}

func main() {
	votes := make([]float64, 5)
	for i := 0; i < 5; i++ {
		votes[i] = rand.Float64()
	}
	var adj [][]int = [][]int{0: {1, 2}, 1: {0, 2}, 2: {0, 3, 1}, 3: {2, 4}, 4: {3}}
	vals := flood(votes, adj, 150)
	if vals[0] >= 0.5 {
		fmt.Println("Majority vote of 1 with the mean ", vals[0])
	} else if vals[0] < 0.5 {
		fmt.Println("Majority vote of 0 with the mean ", vals[0])
	}
}
