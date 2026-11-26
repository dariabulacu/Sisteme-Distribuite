package main

import (
	"fmt"
	"math/rand"
	"sync"
)

//la fiecare iteratie se decide nrul de noduri malitioase si apoi aleator care sunt nodurile malitioase
//doua functii - runda 1 un nod malitios poate sa trasnmita orice sau o val opusa majoritatii
// runda 2 - val opusa majoritatii
// restul - broadcast malitios (1-rez pe care vrem sa l broadcast uim)
//se afiseaza oricare dintre val unui nod => consensul
//bizantinii se schimba random la fiecare iteratie -> se genereaza care sunt dupa

type Message struct {
	SenderId int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}
type Node struct {
	id          int
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
}

func nodeByz(n, s int) []bool {
	isByz := make([]bool, n)
	if s == 0 {
		return isByz
	}
	//generare de noduri bizantine dintre cele s
	f := rand.Intn(s + 1)
	perm := rand.Perm(n)
	for i := 0; i < f; i++ {
		isByz[perm[i]] = true
	}
	return isByz
}

func proc(node *Node, nodes []*Node, maj []int, mul []int, wg *sync.WaitGroup) {
	defer wg.Done()
	//daca e bizantin trimitem o valoare falsa
	if node.isByzantine {
		//bcast malicious state (n am citit pdf ul scuze pentru ca n am facut functiile astea)
		for _, nd := range nodes {
			nd.inbox <- Message{SenderId: node.id, Round: 1, Value: 1 - node.x}
		}
	} else {
		for _, nd := range nodes {
			nd.inbox <- Message{SenderId: node.id, Round: 1, Value: node.x}
		}
	}
	//calculam voturile primite stiind ca nodul curent primeste exact n mesaje
	cnt0, cnt1 := 0, 0
	for i := 0; i < node.n; i++ {
		m := <-node.inbox
		if m.Value == 1 {
			cnt1++
		} else {
			cnt0++
		}
	}
	if cnt1 > cnt0 {
		maj[node.id] = 1
		mul[node.id] = cnt1
	} else {
		maj[node.id] = 0
		mul[node.id] = cnt0
	}

}

func procT(node *Node, tie []int, wg *sync.WaitGroup) {
	defer wg.Done()
	//fiecare nod asteapta pentru valorile trimise de catre rege
	m := <-node.inbox
	tie[node.id] = m.Value
}

func round1(n int, nodes []*Node, boolByz []bool) ([]int, []int) {
	maj := make([]int, n)
	mul := make([]int, n)

	for i := 0; i < n; i++ {
		nodes[i].inbox = make(chan Message, n)
		nodes[i].isByzantine = boolByz[i]
	}
	wg := sync.WaitGroup{}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go proc(nodes[i], nodes, maj, mul, &wg)
	}
	wg.Wait()
	return maj, mul
}

func round2(n int, t int, nodes []*Node, maj []int) []int {
	tie := make([]int, n)
	for i := 0; i < n; i++ {
		nodes[i].inbox = make(chan Message, 1)
	}
	king := nodes[t]
	if king.isByzantine {
		//bcast malicious tie
		for _, nd := range nodes {
			nd.inbox <- Message{SenderId: king.id, Round: 2, Value: 1 - king.x}
		}
	} else {
		for _, nd := range nodes {
			nd.inbox <- Message{SenderId: king.id, Round: 2, Value: king.x}
		}
	}
	wg := sync.WaitGroup{}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go procT(nodes[i], tie, &wg)
	}
	wg.Wait()
	return tie
}
func floodByz(n int, s int, v []int) ([]int, []bool) {
	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{id: i, x: v[i], s: s, n: n}
	}
	boolByz := make([]bool, n)
	for t := 0; t <= s+1; t++ {
		boolByz := nodeByz(n, s)
		for i := range boolByz {
			if boolByz[i] {
				fmt.Println("Nodul ", i, " bizantin la iteratia ", t)
			}
		}
		maj, mul := round1(n, nodes, boolByz)
		tie := round2(n, t, nodes, maj)
		//facem update la starea nodurilor luand in considerare faptul ca nodurile bizantine doar trimit informatii eronate
		//mult > n/2 + s
		for i := 0; i < n; i++ {
			if 2*mul[i] > n+2*s {
				//avem siguranta in consens fara a lua in considerare regele
				nodes[i].x = maj[i]
			} else {
				//ne luam dupa valoare regelui
				nodes[i].x = tie[i]
			}
		}

	}
	x := make([]int, n)
	for i := 0; i < n; i++ {
		x[i] = nodes[i].x
	}
	return x, boolByz
}

func main() {
	var n, s int
	fmt.Scan(&n, &s)
	v := make([]int, n)
	for i := range v {
		fmt.Scan(&v[i])
	}
	if n <= 4*s {
		fmt.Println("Consensul binzantin nu este garantat")
		return
	}

	final, boolByz := floodByz(n, s, v)
	//luam primul nod care nu este bizantin si verificam daca celelalte sunt corecte
	corr := -1
	for i := 0; i < n; i++ {
		if boolByz[i] {
			continue
		}
		if corr == -1 {
			corr = i
		} else if final[i] != final[corr] {
			fmt.Println("Nodurile ", i, " si ", corr, " nu au aceeasi valoare")
		}
	}
	fmt.Println("Valoare de consens ", final[corr])

}

//la fiecare iteratite se decide aleatoriu nr de noduri malitioase PROBLEMA -> nu e garantata convergenta
//ok deci avem n noduri dintre care s sunt bizantine. la final trebuie sa
//1 am ajuns la un consens in care fiecare nod normal are aceeasi valoare si
//2 de preferat sa aiba val majoritatii de la inceput
//feicare iteratie din cele s+2 are doua runde
//1 fiecare nod facde broadcast la val sa proprie si se calculeaza majoritatea si cate val au determinat majoritatea
//2 regele face broadcast la propria sa maj ca si valoare de tie in care daca
//		mult > n/2 + s atunci x = majority (exista siguranta fara rege)
//		altfel x = tie (avem nevoie de rege)
