package raft

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type State int

const (
	Follower State = iota
	Candidate
	Leader
)

type Node struct {
	mu          sync.Mutex
	ID          int
	state       State
	currentTerm int
	votedFor    int
	log         []LogEntry

	// Network
	peers []int

	// Timers
	electionResetEvent time.Time
}

type LogEntry struct {
	Command string
	Term    int
}

func NewNode(id int, peers []int) *Node {
	return &Node{
		ID:          id,
		state:       Follower,
		currentTerm: 0,
		votedFor:    -1,
		peers:       peers,
	}
}

func (n *Node) Start() {
	go n.runElectionTimer()
}

func (n *Node) runElectionTimer() {
	timeoutDuration := n.electionTimeout()
	n.mu.Lock()
	termStarted := n.currentTerm
	n.mu.Unlock()
	fmt.Printf("[Node %d] Started election timer for term %d\n", n.ID, termStarted)

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		<-ticker.C

		n.mu.Lock()
		if n.state != Candidate && n.state != Follower {
			n.mu.Unlock()
			return
		}

		if termStarted != n.currentTerm {
			n.mu.Unlock()
			return
		}

		if elapsed := time.Since(n.electionResetEvent); elapsed >= timeoutDuration {
			fmt.Printf("[Node %d] Election timeout! Starting election.\n", n.ID)
			n.startElection()
			n.mu.Unlock()
			return
		}
		n.mu.Unlock()
	}
}

func (n *Node) startElection() {
	n.state = Candidate
	n.currentTerm++
	n.votedFor = n.ID
	n.electionResetEvent = time.Now()
	fmt.Printf("[Node %d] Becomes Candidate for term %d\n", n.ID, n.currentTerm)
	// In a real implementation, we would send RequestVote RPCs here
}

func (n *Node) electionTimeout() time.Duration {
	// Raft requires a randomized election timeout between 150ms and 300ms
	return time.Duration(150+rand.Intn(150)) * time.Millisecond
}

func (n *Node) State() (int, State) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.currentTerm, n.state
}
