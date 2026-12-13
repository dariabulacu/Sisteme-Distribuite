package main

import (
	"fmt"
	"sync"
)

type Operation struct {
	t  string //ins del noop
	p  int    //pos of the inserted character
	c  rune   //ins/del character
	id int    //client id that executes the operation
}

type Message struct {
	t   string //type of operation from the main (ins/del/read/sync), send from client to server and recv from server to client
	op  Operation
	src int //the node that sent the message
	ch  chan string
}
type Client struct {
	id         int
	local_copy []rune      // local copy of the document, saved as an array of runes so that UTF-8 gives us the p-th character not the p-th byte
	buffer     []Operation //local operations that the server didn't receive yet
	inbox      chan Message
}

type Server struct {
	document []rune //the document with the current changes
	n        int
	inbox    chan Message
}

func IT(o1, o2 Operation) Operation {
	if o1.t == "noop" || o2.t == "noop" {
		return o1
	}
	switch {
	case o1.t == "ins" && o2.t == "ins":
		if o2.p < o1.p || (o1.p == o2.p && o2.id < o1.id) {
			o1.p++
		}
	case o1.t == "ins" && o2.t == "del":
		//a char was inserted on the pos or before the pos we want to delete
		if o2.p < o1.p {
			o1.p--
		}
	case o1.t == "del" && o2.t == "ins":
		if o2.p <= o1.p {
			o1.p++
		}
	case o1.t == "del" && o2.t == "del":
		if o2.p < o1.p {
			o1.p--
		} else if o2.p == o1.p {
			return Operation{t: "noop", id: o1.id}
		}
	}
	return o1
}
func apply(doc []rune, op Operation) []rune {
	//apply a change to the document
	switch op.t {
	case "ins":
		//insert the char from the operation at the pos p in the document
		res := make([]rune, 0, len(doc)+1)
		res = append(res, doc[:op.p]...)
		res = append(res, op.c)
		res = append(res, doc[op.p:]...)
		return res
	case "del":
		//delete the char from the pos p from the document
		res := make([]rune, 0, len(doc)-1)
		res = append(res, doc[:op.p]...)
		res = append(res, doc[op.p+1:]...)
		return res
	}
	return doc
}
func receive(client *Client, S Operation) {
	//concurrency between the new s op and the operations from the buffer bcs they were created from the last sync
	newBuffer := []Operation{}
	for _, L := range client.buffer {
		//we adapt L to S for the server because L will reach the server eventually
		newBuffer = append(newBuffer, IT(L, S))
		//S adapted to L for the local replica, Li+1 was created after so it will apply on the new S
		S = IT(S, L)
	}
	client.buffer = newBuffer
	//s now includes the effect of all the ops from the buffer
	client.local_copy = apply(client.local_copy, S)
}

func procServer(server *Server, clients []*Client, wg *sync.WaitGroup) {
	defer wg.Done()
	for mes := range server.inbox {
		if mes.t == "SEND" {
			server.document = apply(server.document, mes.op)
			rep := make(chan string, server.n)
			for i := range server.n {
				if i != mes.src {
					clients[i].inbox <- Message{t: "RECV", op: mes.op, src: mes.src, ch: rep}
				}
			}
			ack := 0
			//send acknowledgment to every client about the update
			for ack < server.n-1 {
				<-rep
				ack++
			}
			//we let the client know that the op was applied and the message has been sent to everyone
			mes.ch <- ""
		}
	}
}
func procClient(client *Client, server *Server, wg *sync.WaitGroup) {
	defer wg.Done()
	for mes := range client.inbox {
		switch mes.t {
		case "READ":
			mes.ch <- "\"" + string(client.local_copy) + "\""
		case "INS", "DEL":
			//we apply the operation locally
			client.local_copy = apply(client.local_copy, mes.op)
			//we save the operation in the buffer to send it to the server
			client.buffer = append(client.buffer, mes.op)
			//we announce that the operation has been applied and ended
			mes.ch <- ""
		case "SYNC":
			//we send the operations from the clients buffer to the server and wait to send them to the other clients before sneding the next one
			for _, op := range client.buffer {
				rep := make(chan string, 1)
				server.inbox <- Message{t: "SEND", op: op, src: mes.src, ch: rep}
				<-rep
			}
			client.buffer = []Operation{}
			mes.ch <- ""
		case "RECV":
			//the server sent an operation from another client, concurrent with the ones we have
			receive(client, mes.op)
			mes.ch <- "ACK"
		}
	}
}
func operationalTransf(n int, cmd []Message) []string {
	server := &Server{document: []rune{}, n: n, inbox: make(chan Message, n)}
	clients := make([]*Client, n)
	for i := range n {
		clients[i] = &Client{id: i, local_copy: []rune{}, buffer: []Operation{}, inbox: make(chan Message, n)}
	}
	wg := sync.WaitGroup{}
	wg.Add(n + 1)
	go procServer(server, clients, &wg)
	for i := range n {
		go procClient(clients[i], server, &wg)
	}
	res := []string{}
	for _, c := range cmd {
		//we want the main to wait for every command to finish before the next one so we make a personal reply channel
		rep := make(chan string, 1)
		switch c.t {
		case "INS", "DEL":
			clients[c.src].inbox <- Message{t: c.t, op: c.op, src: c.src, ch: rep}
			<-rep
		case "READ":
			clients[c.src].inbox <- Message{t: "READ", src: c.src, ch: rep}
			res = append(res, <-rep)

		case "SYNC":
			for i := range n {
				clients[i].inbox <- Message{t: "SYNC", src: i, ch: rep}
				<-rep
			}
		}
	}
	for i := range n {
		close(clients[i].inbox)
	}
	close(server.inbox)
	wg.Wait()
	return res
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)
	commands := make([]Message, m)
	for i := range m {
		fmt.Scan(&commands[i].t)
		switch commands[i].t {
		case "INS":
			var c string
			//who sent the command, the position on which the char is inserted and the char
			fmt.Scan(&commands[i].src, &commands[i].op.p, &c)
			commands[i].op.t = "ins"
			commands[i].op.c = []rune(c)[0]
			commands[i].op.id = commands[i].src
		case "DEL":
			fmt.Scan(&commands[i].src, &commands[i].op.p)
			commands[i].op.t = "del"
			commands[i].op.id = commands[i].src
		case "READ":
			fmt.Scan(&commands[i].src)
		case "SYNC":
		}
	}
	res := operationalTransf(n, commands)
	for _, r := range res {
		fmt.Printf("%s\n", r)
	}

}
