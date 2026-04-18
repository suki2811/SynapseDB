# 🧠 SynapseDB

**SynapseDB** is a distributed, self-healing key-value store built in Go, featuring real-time cluster visualization and intelligent request routing.

Designed to demonstrate modern distributed systems principles (Sharding, Replication, Health Monitoring), SynapseDB provides a "Visible Core" that lets you see data moving through the cluster in real time.

---

## 🚀 Key Features

-   ⚡ **Distributed KV Store**: Sharding based on **Consistent Hashing** with virtual nodes for balanced distribution.
-   🛡️ **Self-Healing Replication**: Synchronous 2-replica model ensuring high availability during node failures.
-   🧠 **Smart Request Routing**: Intelligent gateway using **EWMA (Exponentially Weighted Moving Average)** latency tracking to route to the fastest healthy node.
-   🌐 **Live Cluster Visualizer**: High-fidelity React + D3.js dashboard showing real-time request pulses and node health status.
-   🧪 **Chaos Mode**: Interactive failure simulation to test the system's resilience live.
-   📊 **Observability**: Built-in metrics aggregator for QPS, Latency, and Error rates.

---

## 🏗️ Architecture

```mermaid
graph TD
    User([User]) --> Gateway[Synapse Gateway]
    Gateway --> HashRing{Consistent Hash Ring}
    HashRing --> Node1[Node 8001]
    HashRing --> Node2[Node 8002]
    HashRing --> Node3[Node 8003]
    Gateway --> Metrics[Metrics Engine]
    Metrics --> UI[React Visualizer]
```

-   **Gateway**: The entry point. Handles routing, replication, and load balancing.
-   **Nodes**: Independent Go processes with in-memory storage and **Write-Ahead Logging (WAL)**.
-   **Visualizer**: Synchronizes with the Gateway via WebSockets to show live cluster state.

---

## 🛠️ Tech Stack

-   **Backend**: Go (TCP RPC, net/http)
-   **Frontend**: React, TypeScript, Vite, Tailwind CSS
-   **Visualization**: D3.js, Framer Motion
-   **Persistence**: Custom WAL (Write-Ahead Log)

---

## 🏃 Getting Started

### 1. Prerequisites
-   **Go** (v1.22+)
-   **Node.js** (v18+)

### 2. Run the Backend
The backend consists of 3 storage nodes and a gateway.
```powershell
./run_backend.ps1
```

### 3. Run the Visualizer
```bash
cd frontend
npm install
npm run dev
```

Open your browser at `http://localhost:5173` to see SynapseDB in action.

---

## 🧪 Chaos Testing
Use the **"Chaos Mode"** button in the UI to instantly kill a node. Watch the system:
1. Detect the failure via heartbeats.
2. Route traffic to the backup replica seamlessly.
3. Animate the node state change live in the graph.

---

## 📝 Resume Bullet
> Designed and implemented a distributed key-value store in Go with consistent hashing and 2-replica synchronization. Built a real-time D3.js visualizer to monitor cluster health, request flow, and latency-aware routing (EWMA), supporting automatic failover during node crashes.
