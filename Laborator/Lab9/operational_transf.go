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

		}
	}
}

func operationalTransf(n int, cmd []Message) []string {
	server := Server{document: []rune{}, n: n, inbox: make(chan Message, n)}
	clients := make([]*Client, n)
	for i := range n {
		clients[i] = &Client{id: i, local_copy: []rune{}, buffer: []Operation{}, inbox: make(chan Message, n)}
	}
	wg := sync.WaitGroup{}
	wg.Add(n + 1)
	go procServer(server, clients, &wg)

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
