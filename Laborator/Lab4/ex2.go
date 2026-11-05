package main

import (
	"fmt"
	"sync"
)

func proc(id int, max []int, outEdge []chan int, inEdge []chan int, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	//for every node in the graph we receive the ids from the neighbors
	//and send our (updated if needed) id to our other neighbors
	for i := 0; i < n; i++ {
		for _, out := range outEdge {
			out <- max[id]
		}
		for _, in := range inEdge {
			m := <-in
			if m > max[id] {
				max[id] = m
			}
		}
	}
}

func flood(ids []int, adj [][]int) []int {
	n := len(ids)
	//build channels between edges where the node writes to and the neighbor reads from
	outEdge := make([][]chan int, n)
	inEdge := make([][]chan int, n)
	for node := 0; node < n; node++ {
		for _, neigh := range adj[node] {
			ch := make(chan int, 1)
			outEdge[node] = append(outEdge[node], ch)
			inEdge[neigh] = append(inEdge[neigh], ch)
		}
	}
	//keep account of the updates between the cc and their max ids
	maxId := make([]int, n)
	copy(maxId, ids)
	wg := sync.WaitGroup{}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go proc(i, maxId, outEdge[i], inEdge[i], n, &wg)
	}
	wg.Wait()
	return maxId
}
func main() {
	ids := []int{1, 68, 34, 2, 5}
	adj := [][]int{0: {1}, 1: {2}, 2: {0, 3}, 3: {2, 4}, 4: {3}}
	res := flood(ids, adj)
	fmt.Println("Current knowledge of the leader per node ", res)

}
