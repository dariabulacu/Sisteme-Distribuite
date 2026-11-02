package main

import (
	"fmt"
	"sync"
)

// implement the kosaraju alg to find the number of strongly connnected components
// and mark them with their own id
func findCC(adj [][]int) ([]int, int) {
	n := len(adj)
	adjTrans := make([][]int, n)
	for i := 0; i < n; i++ {
		for _, j := range adj[i] {
			adjTrans[j] = append(adjTrans[j], i)
		}
	}
	viz := make([]bool, n)
	var order []int
	var dfs func(node int)
	dfs = func(node int) {
		viz[node] = true
		for _, neigh := range adj[node] {
			if !viz[neigh] {
				dfs(neigh)
			}
		}
		order = append(order, node)
	}
	for i := 0; i < n; i++ {
		if !viz[i] {
			dfs(i)
		}
	}
	cc := make([]int, n)
	for i := 0; i < n; i++ {
		cc[i] = -1
	}
	cnt := 0
	var dfsTrans func(node int)
	dfsTrans = func(node int) {
		cc[node] = cnt
		for _, neigh := range adjTrans[node] {
			if cc[neigh] == -1 {
				dfsTrans(neigh)
			}
		}
	}
	for i := n - 1; i >= 0; i-- {
		node := order[i]
		if cc[node] == -1 {
			dfsTrans(node)
			cnt++
		}
	}
	return cc, cnt
}

// add the corresponding edges between the cc so that they can communicate their leader id knowledge
func addEdges(adj [][]int) [][2]int {
	n := len(adj)
	//get the connected components and how many are there and start connecting them
	cc, cnt := findCC(adj)
	//make a representative node per cc that can later on pass forward max id
	ccRep := make([]int, cnt)
	for i := 0; i < cnt; i++ {
		ccRep[i] = -1
	}
	for node := 0; node < n; node++ {
		//if the cc doesn't have a rep
		if ccRep[cc[node]] == -1 {
			ccRep[cc[node]] = node
		}
	}
	var newEdges [][2]int
	//add a link edge between all the representatives of each consecutive cc
	//to form a unidirectional ring type of situation
	if cnt > 1 {
		for i := 0; i < cnt; i++ {
			newEdges = append(newEdges, [2]int{ccRep[i], ccRep[(i+1)%cnt]})
		}
	}
	return newEdges
}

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

func flood(ids []int, adj [][]int, newEdge [][2]int) []int {
	n := len(ids)
	completeGraph := make([][]int, n)
	for node := 0; node < n; node++ {
		completeGraph[node] = append(completeGraph[node], adj[node]...)
	}
	//appending the added edges between the cc
	for _, e := range newEdge {
		completeGraph[e[0]] = append(completeGraph[e[0]], e[1])
	}
	//build channels between edges where the node writes to and the neighbor reads from
	outEdge := make([][]chan int, n)
	inEdge := make([][]chan int, n)
	for node := 0; node < n; node++ {
		for _, neigh := range completeGraph[node] {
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
	adj := [][]int{0: {1}, 1: {2}, 2: {0}, 3: {2, 4}, 4: {}}
	newEdges := addEdges(adj)
	res := flood(ids, adj, newEdges)
	fmt.Println("Current knowledge of the leader per node ", res)

}
