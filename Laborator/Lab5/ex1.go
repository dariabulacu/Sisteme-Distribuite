package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Robot struct {
	x, y float64
}

// euclidian distance for adding/removing connections between robots (depending on the given radius)
func euclidian(x1 float64, x2 float64, y1 float64, y2 float64) float64 {
	x := (x1 - x2) * (x1 - x2)
	y := (y1 - y2) * (y1 - y2)
	dist := math.Sqrt(float64(x + y))
	return dist
}

// verifying if the robots have converged to the same position
func valid(x1, x2, y1, y2 float64) bool {
	return math.Abs(x1-x2) < 1e-6 && math.Abs(y1-y2) < 1e-6
}

// seeing how many active robots (that have not converged into one another) are left for iteration purposes
func activeRobots(act []bool) int {
	cnt := 0
	for i := range act {
		if act[i] {
			cnt++
		}
	}
	return cnt
}

// refactoring the graph based on the updated positions and the active robots left for each iteration
func graph(sliceRobot []Robot, active []bool, r float64) [][]int {
	gr := make([][]int, len(sliceRobot))
	for i := range len(sliceRobot) {
		if !active[i] {
			continue
		}
		for j := i + 1; j < len(sliceRobot); j++ {
			if active[j] && euclidian(sliceRobot[i].x, sliceRobot[j].x, sliceRobot[i].y, sliceRobot[j].y) <= r {
				gr[i] = append(gr[i], j)
				gr[j] = append(gr[j], i)
			}
		}
	}
	return gr
}

func proc(id int, robotState []Robot, inChan []chan Robot, outChan []chan Robot, wg *sync.WaitGroup) {
	defer wg.Done()
	//send the current positon to all the other neighboring robots
	for _, out := range outChan {
		out <- robotState[id]
	}
	poz_x := robotState[id].x
	poz_y := robotState[id].y
	//compute the new position based on the avg of all the other positions of the neighbors
	for _, in := range inChan {
		newRobot := <-in
		poz_x += newRobot.x
		poz_y += newRobot.y
	}
	robotState[id].x = (poz_x) / float64(len(inChan)+1)
	robotState[id].y = (poz_y) / float64(len(inChan)+1)
}

func flood(n int, active []bool, sliceRobot []Robot, r float64, it int) []Robot {
	for range it {
		//remake the graph for each iteration and the channels from where the neighbors can read from and where the robot can announce to
		gr := graph(sliceRobot, active, r)
		inChans := make([][]chan Robot, n)
		outChans := make([][]chan Robot, n)
		for rob := 0; rob < n; rob++ {
			for _, robn := range gr[rob] {
				ch := make(chan Robot, 1)
				outChans[rob] = append(outChans[rob], ch)
				inChans[robn] = append(inChans[robn], ch)
			}
		}
		robotState := make([]Robot, n)
		//using a copy of the current positions to update so that each update remains locally
		copy(robotState, sliceRobot)
		wg := sync.WaitGroup{}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go proc(i, robotState, inChans[i], outChans[i], &wg)
		}
		wg.Wait()
		sliceRobot = robotState
		//make any robot that has the same position as the others inactive and keep only one for that position
		for i := 0; i < n; i++ {
			if !active[i] {
				continue
			}
			for j := i + 1; j < n; j++ {
				if active[j] && valid(sliceRobot[i].x, sliceRobot[j].x, sliceRobot[i].y, sliceRobot[j].y) {
					active[j] = false
				}
			}
		}
		if activeRobots(active) == 1 {
			break
		}
	}
	return sliceRobot
}

func main() {
	file, err := os.Open("pozitii.txt")
	if err != nil {
		fmt.Println("Eroare la citirea din fisier ", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	n, err := strconv.Atoi(scanner.Text())
	sliceRobot := make([]Robot, 0, n)
	if err != nil {
		fmt.Println("Eroare la citirea din fisier ", err)
	}
	for scanner.Scan() {
		sliceIn := strings.Fields(scanner.Text())
		if len(sliceIn) < 2 {
			continue
		}
		x, err := strconv.ParseFloat(sliceIn[0], 64)
		y, err1 := strconv.ParseFloat(sliceIn[1], 64)
		if err != nil {
			fmt.Println("Eroare la citirea din fisier ", err)
		}
		if err1 != nil {
			fmt.Println("Eroare la citirea din fisier ", err1)
		}
		rob := Robot{x, y}
		sliceRobot = append(sliceRobot, rob)
	}
	radius := 30.0
	active := make([]bool, n)
	for i := range active {
		active[i] = true
	}
	res := flood(n, active, sliceRobot, radius, 200)
	for i, a := range active {
		if a {
			fmt.Println("Robotul activ ", i, " converge catre pozitia ", res[i])
		}
	}
}

//ok deci eu in mom asta am un graf care reprezinta legaturile dintre robotii dintr o topologie
//la fiecare iteratie eu dau update la pozitiile robotilor in topologie prin update local al mediei vecinilor
//automat trebuie sa pastrez ideea de updatare a grafului pentru ca se adauga/scot muchii intre roboti
//deci eu pentru fiecare iteratie basically trebuie sa dau update la graf si de asemenea sa vad daca unele pozitii nu
//au devenit una singura si in acest caz sa dau update si sa scad numarul de roboti disponibil pentru a nu influenta media??
//deci
//1. ma aflu in iteratie
//2. fac canalele de comunicare dintre robotii din iteratia respectiva
//3. pentru fiecare robot in parte trebuie sa pornesc procesul de ascultare si trimitere de pozitii si update de medie
//4. dupa ce s-a terminat wg.wait() trebuie sa refac graful pentru procesarea de noile pozitii unde
//		4.1 pozitiile care au o diferenta absoluta < 1e-6  ig trebuie sa convearga la o unica poz deci fac si eu min(id) (also la mn id ul este index ul din slice ul de roboti)
//		4.2 trebuie sa recalculez pentru fiecare pereche de roboti distanta euclidiana si sa vad daca mai exista muchii intre cei doi si daca s a rupt sau s a adaugat
//5. daca in graful meu a ramas un singur robot activ (mai am doar o cheie ig) atunci s a terminat algo
