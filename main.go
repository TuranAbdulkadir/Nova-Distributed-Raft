package main

import (
	"fmt"
	"time"

	"github.com/TuranAbdulkadir/Nova-Distributed-Raft/raft"
)

func main() {
	fmt.Println("Nova Distributed Consensus System (Raft Protocol)")
	fmt.Println("Starting 3-node cluster simulation...")

	peers := []int{0, 1, 2}
	
	node0 := raft.NewNode(0, peers)
	node1 := raft.NewNode(1, peers)
	node2 := raft.NewNode(2, peers)

	node0.Start()
	node1.Start()
	node2.Start()

	// Let the simulation run for a bit to show leader election
	time.Sleep(1 * time.Second)

	fmt.Println("Simulation ended.")
}
