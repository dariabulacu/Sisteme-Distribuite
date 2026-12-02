package main

import (
	"fmt"
	"sync"
)

type Message struct {
	t            string //the message type - W/R/W1/W2...
	id, val, src int    // the target node (that is the primary for W2, the other backup nodes for W3 and the inititator for W5),
	// the value that needs to be written in case of W, the node that sent the mess
	ch chan int //the communication channel for the reply between client-node for R1/W1
}

type Node struct {
	id, x, n int
	inbox    chan Message
	client   chan int //the inbox of the client that is waiting for the response

}

func primaryWrite(node *Node, nodes []*Node, val int, id int) {
	node.x = val
	for i := 1; i < node.n; i++ {
		nodes[i].inbox <- Message{t: "W3", id: i, val: val, src: 0}
		fmt.Printf("Primary node 0 sends updates to backup node %d \n", i)
	}
	//waiting for all the backup nodes to send back the ack of the updated value
	ack := 0
	for ack < node.n-1 {
		m := <-node.inbox
		if m.t == "W4" {
			ack++
			fmt.Printf("Received ACK from node %d \n", m.src)
		}
	}
	//the primary holds the clients channel and sends the response to it
	if id == 0 {
		node.client <- val
		fmt.Printf("Primary node confirms to the client\n")
	} else {
		//the initiator holds the clients channels and sends the response to it
		nodes[id].inbox <- Message{t: "W5", id: id, val: val, src: 0}
		fmt.Printf("Primary node confirms to the initiator %d \n", id)
	}
}

func proc(node *Node, nodes []*Node, wg *sync.WaitGroup) {
	defer wg.Done()
	for mes := range node.inbox {
		switch mes.t {
		//if the client requests the value we send the local copy of our value
		case "R1":
			mes.ch <- node.x
			fmt.Printf("Sending requested %d val from node %d \n", node.x, node.id)

		case "W1":
			//we keep the client so we can send the response back
			node.client = mes.ch
			if node.id != 0 {
				//we redirect the message to the primary node through the next hop
				nodes[0].inbox <- Message{t: "W2", id: 0, val: mes.val, src: node.id}
			} else {
				primaryWrite(node, nodes, mes.val, 0)
			}
		case "W2":
			//the primary receives the fwd write and runs it
			primaryWrite(node, nodes, mes.val, mes.src)
		//the backup node udpates its value and needs to send an ACK to the primary node
		case "W3":
			node.x = mes.val
			nodes[0].inbox <- Message{t: "W4", id: 0, val: mes.val, src: node.id}

		case "W5":
			//primary confirms that all the backups have been updated and we need to confirm back to the client
			node.client <- mes.val
			fmt.Printf("Node %d confirms the client \n", node.id)
		}
	}
}

func remoteWrite(n int, m int, ops []Message) []int {
	nodes := make([]*Node, n)
	for i := range n {
		nodes[i] = &Node{id: i, x: 0, n: n, inbox: make(chan Message, n)}
	}
	wg := sync.WaitGroup{}
	for i := range n {
		wg.Add(1)
		go proc(nodes[i], nodes, &wg)
	}
	res := []int{}
	for _, o := range ops {
		//personal reply channel for the client to receive the response
		rep := make(chan int, 1)
		switch o.t {
		case "R":
			nodes[o.id].inbox <- Message{t: "R1", id: o.id, ch: rep}
			fmt.Printf("Sending a read request to node %d \n", o.id)
			res = append(res, <-rep)
		case "W":
			fmt.Printf("Sending a write request to node %d with val %d \n", o.id, o.val)
			nodes[o.id].inbox <- Message{t: "W1", id: o.id, val: o.val, ch: rep}
			//we wait for the W5 ACK to know that the write has been completed
			<-rep

		}
	}
	for i := 0; i < n; i++ {
		close(nodes[i].inbox)
	}
	wg.Wait()
	return res
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)
	ops := make([]Message, m)
	for i := range m {
		fmt.Scan(&ops[i].t, &ops[i].id)
		if ops[i].t == "W" {
			fmt.Scan(&ops[i].val)
		}
	}
	res := remoteWrite(n, m, ops)
	for _, r := range res {
		fmt.Println(r)
	}
}

//ok deci eu basically am doua situatii de inceput clientul care face un R si automat intram in R1/R2 astfel incat nodul la care face request ii da direct copia sa locala
//si W la un anumit nod care in acel context intra imd in cazul de W1. Nodul in acel moment verifica daca este primar sau nu :
//1 . nu este primar si in acel moment ii trimite primarului un W2 cu val pe care vrea sa o scrie clientul pentru a o putea reactualiza
// in acel moment primarul trimite mesaje pentru toate back up urile pentru a si actualiza copia si avem operatie blocanta pentru toate ack urile primite inapoi
//dupa ce s au primit toate ack urile (s-au primit mesajele cu nodul de back up actualizat) se intra in W5 unde trimite inapoi nodului care a initiat operatia de scriere un ack ca sa trimita inapoi clientului val actualizata ceruta
//2. este primar si trece direct la W3 pentru ca n are sens sa si trimita lui insusi valoare si reia W3 si W4 pentru back up uri
//pentru ca este primar inseamna ca poate sa i trimita direct clientului valoarea scrisa ceruta
