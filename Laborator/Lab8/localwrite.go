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
	id, x, n, primary int //holds the current primary node
	inbox             chan Message
}

func syncBackup(node *Node, nodes []*Node) {
	for i := range node.n {
		if i != node.id {
			nodes[i].inbox <- Message{t: "W4", id: i, val: node.x, src: node.id}
		}
	}
	//waiting for all the backup nodes to send back the ack of the updated value
	ack := 0
	for ack < node.n-1 {
		m := <-node.inbox
		if m.t == "W5" {
			ack++
			fmt.Printf("Received ACK from node %d \n", m.src)
		}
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
			if node.primary != node.id {
				//request the x object and coordination right (W2) from the now old primary node so we can update the current ones status
				a := node.primary
				nodes[a].inbox <- Message{t: "W2", id: a, src: node.id}
				//we wait for the response from the old primary node
				for {
					m := <-node.inbox
					if m.t == "TRANSFER" {
						node.x = m.val
						break
					}
				}
				//the node is now primary and we announce the other nodes about the transfer except the current primary node and the old one
				node.primary = node.id
				for i := range node.n {
					if i != node.primary && i != a {
						nodes[i].inbox <- Message{t: "PRIMARY", id: i, src: node.primary}
					}
				}
			}
			//W3 local write and immediate confirmation to the client without updating the backup nodes
			node.x = mes.val
			mes.ch <- mes.val
		case "W2":
			//we make the old primary node give up its right and the x val
			nodes[mes.src].inbox <- Message{t: "TRANSFER", id: mes.src, val: node.x, src: node.id}
			node.primary = mes.src

		case "PRIMARY":
			node.primary = mes.src

		case "SYNC":
			if node.primary != node.id {
				//we send the message to the primary node
				nodes[node.primary].inbox <- mes
			} else {
				syncBackup(node, nodes)
				mes.ch <- node.x
			}
		case "W4":
			//the back up nodes update their x val and send the ACK to the current primary node
			node.x = mes.val
			nodes[mes.src].inbox <- Message{t: "W5", id: mes.src, src: node.id}
		}
	}
}

func localWrite(n int, m int, ops []Message) []int {
	nodes := make([]*Node, n)
	for i := range n {
		nodes[i] = &Node{id: i, x: 0, n: n, primary: 0, inbox: make(chan Message, n)}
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
			//we wait for the confirmation (W3) that the local write has been done
			<-rep
		case "SYNC":
			//the client doesnt know who the current primary node is so it sends it to node 0 to pass it fwd if it fits
			nodes[0].inbox <- Message{t: "SYNC", ch: rep}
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
		fmt.Scan(&ops[i].t)
		switch ops[i].t {
		case "R":
			fmt.Scan(&ops[i].id)
		case "W":
			fmt.Scan(&ops[i].id, &ops[i].val)
		case "SYNC":
		}
	}
	res := localWrite(n, m, ops)
	for _, r := range res {
		fmt.Println(r)
	}
}
