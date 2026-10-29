package main

type LamportClock struct{ counter int }

// incrementeaza contorul
func (l *LamportClock) Tick() {
	l.counter++
}
func (l *LamportClock) Send() {
	l.counter++
}
func (l *LamportClock) Receive(ts int) {
	l.counter = max(l.counter, ts) + 1
}

type Message struct{ sender, ts int }
type Event struct {
	process          int
	internal_counter int
	kind             string // "internal", "send", "recv"
}

// TODO: retuneaza true daca a precede b
func less(a, b Event) bool {
	if a.internal_counter < b.internal_counter {
		return true
	} else if a.internal_counter > b.internal_counter {
		return false
	} else {
		return a.process < b.process
	}
}

func main() {

}
