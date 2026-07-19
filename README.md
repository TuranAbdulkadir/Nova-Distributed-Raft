# Nova Distributed Consensus (Raft) 🌐

![Go](https://img.shields.io/badge/Go-1.20-blue.svg)
![Build](https://img.shields.io/badge/build-passing-brightgreen.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

Nova is a fault-tolerant distributed consensus system built from scratch in Go, implementing the famous **Raft Consensus Protocol**. This project demonstrates deep understanding of distributed systems, leader election, log replication, and concurrent programming in Go.

## 🧠 Architecture Overview

Raft is a consensus algorithm designed to be easy to understand. It is equivalent in fault-tolerance and performance to Paxos.

```mermaid
graph TD
    Client[Client Request] --> Leader(Leader Node)
    Leader -->|AppendEntries RPC| Follower1(Follower Node)
    Leader -->|AppendEntries RPC| Follower2(Follower Node)
    Follower1 -->|Ack| Leader
    Follower2 -->|Ack| Leader
    Leader -->|Commit| StateMachine[(Persistent State Machine)]
```

### Core Mechanisms Implemented:
1. **Leader Election:** Heartbeat timeouts trigger elections. Nodes transition between `Follower`, `Candidate`, and `Leader` states.
2. **Log Replication:** The leader accepts client commands, appends them to its log, and replicates them safely to follower nodes.
3. **Safety:** Guarantees that if any state machine applies a log entry, no other state machine will ever apply a different entry for the same log index.

## 🛠️ Build & Installation

### Prerequisites
- Go 1.20+

### Build Instructions
```bash
git clone https://github.com/TuranAbdulkadir/Nova-Distributed-Raft.git
cd Nova-Distributed-Raft
go build -o nova-raft
```

## 💻 Usage

Run the cluster simulation:
```bash
./nova-raft
```

## 👨‍💻 Author
**Abdulkadir Turan** - Backend Developer in Training | Systems Programming Enthusiast

## 📜 License
This project is licensed under the MIT License - see the LICENSE file for details.
