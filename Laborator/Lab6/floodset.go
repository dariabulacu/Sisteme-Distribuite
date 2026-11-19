package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0

	for src := 0; src < n; src++ {
		// BFS din nodul src
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1 // avem un nod la care nu putem ajunge din src
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

// Info reprezinta o pereche (id, valoare) retinuta in memoria unui nod.
type Info struct {
	ID    int
	Value int
}

// Memory este o multime de token-uri (reuniunea se face prin inserare).
type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
}

// because we dont want to send the same map since maps are references, we send a copy of it
func memoryCopy(m Memory) Memory {
	memCopy := make(Memory, len(m))
	for i := range m {
		memCopy[i] = struct{}{}
	}
	return memCopy
}

func sameMemory(m1, m2 Memory) bool {
	if len(m1) != len(m2) {
		return false
	}
	for i := range m1 {
		_, ok := m2[i]
		if !ok {
			return false
		}
	}
	return true
}
func proc(id int, nodes []Node, outChans []chan Memory, inChans []chan Memory, crash bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for _, out := range outChans {
		if !crash || rand.Intn(2) == 0 {
			out <- memoryCopy(nodes[id].M)
		}
		//we dont want the neighbor to wait forever for a message that will never come
		close(out)
	}
	// if the node is crashed it cant receive anymore information
	if crash {
		return
	}
	//we construct the union by inserting the received pairs
	for _, in := range inChans {
		m, ok := <-in
		if !ok {
			continue
		}
		for i := range m {
			nodes[id].M[i] = struct{}{}
		}
	}
}

func flood(nodes []Node, s int, diam int) (int, []bool) {
	n := len(nodes)
	alive := make([]bool, n)
	for i := range n {
		alive[i] = true
	}
	//number of currently crashed nodes and iteration
	c, t := 0, 0
	for {
		//keep account of the crashing or incoming crashing nodes
		crashing := make([]bool, n)
		if c < s && c < n-1 && rand.Intn(2) == 0 {
			//select the first random alive node to crash at this iteration
			c_index := rand.Intn(n)
			for !alive[c_index] {
				c_index = rand.Intn(n)
			}
			crashing[c_index] = true
			c++
			fmt.Println("Node ", c_index, " crashed at iteration ", t)
		}
		outChans := make([][]chan Memory, n)
		inChans := make([][]chan Memory, n)
		for node := 0; node < n; node++ {
			if !alive[node] {
				continue
			}
			for _, neigh := range nodes[node].Neighbors {
				if !alive[neigh] {
					continue
				}
				ch := make(chan Memory, 1)
				outChans[node] = append(outChans[node], ch)
				inChans[neigh] = append(inChans[neigh], ch)
			}
		}
		wg := sync.WaitGroup{}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go proc(i, nodes, outChans[i], inChans[i], crashing[i], &wg)
		}
		wg.Wait()
		//shutdown the nodes that crashed in the t th iteration
		for i := range crashing {
			if crashing[i] {
				alive[i] = false
			}
		}
		if t > (s+1)*diam {
			break
		}
		t++
	}
	return t, alive
}

func main() {
	var n, s int
	fmt.Scan(&n, &s)
	v := make([]int, n)
	for i := range v {
		fmt.Scan(&v[i])
	}
	adj := make([][]int, n)
	sc := bufio.NewScanner(os.Stdin)
	for i := 0; i < n; i++ {
		sc.Scan()
		for strings.TrimSpace(sc.Text()) == "" {
			sc.Scan()
		}
		for _, x := range strings.Fields(sc.Text()) {
			y, _ := strconv.Atoi(x)
			adj[i] = append(adj[i], y)
		}
	}
	diam := diametru(adj)
	if diam == -1 {
		fmt.Println("The graph is not connected")
		return
	}
	nodes := make([]Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = Node{ID: i, Neighbors: adj[i], M: Memory{Info{i, v[i]}: struct{}{}}}
	}
	t, alive := flood(nodes, s, diam)
	//take the first correct node and verify that all the other nodes have the same memory
	correct := -1
	for i := range n {
		if !alive[i] {
			continue
		}
		if correct == -1 {
			correct = i
		} else if !sameMemory(nodes[i].M, nodes[correct].M) {
			fmt.Println("Nodes ", correct, " and ", i, " dont share the same memory")
		}
	}
	res := make([]Info, 0, len(nodes[correct].M))
	for i := range nodes[correct].M {
		res = append(res, i)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	fmt.Println("Diameter of the graph ", diam, " and current stopping iteration ", t)
	for _, info := range res {
		fmt.Printf("(%d, %d) ", info.ID, info.Value)
	}
}
