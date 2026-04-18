import React, { useState, useEffect } from 'react';
import { Skull, AlertTriangle, ShieldCheck } from 'lucide-react';
import ClusterGraph from './components/ClusterGraph';
import Dashboard from './components/Dashboard';

interface ClusterState {
  nodes: string[];
  health: Record<string, boolean>;
}

function App() {
  const [nodes, setNodes] = useState<any[]>([]);
  const [requests, setRequests] = useState<any[]>([]);
  const [stats, setStats] = useState({
    qps: 0,
    latency: 0,
    nodesCount: 0,
    history: [] as any[]
  });

  const fetchState = async () => {
    try {
      const [clusterRes, metricsRes] = await Promise.all([
        fetch('http://localhost:8000/cluster'),
        fetch('http://localhost:8000/metrics')
      ]);
      
      const clusterData: ClusterState = await clusterRes.json();
      const metricsData = await metricsRes.json();
      
      const formattedNodes = clusterData.nodes.map(addr => ({
        id: addr,
        addr: addr,
        status: clusterData.health[addr] ? 'UP' : 'DOWN'
      }));
      setNodes(formattedNodes);
      setStats(prev => {
        const newHistory = [...prev.history.slice(-19), { time: new Date().toLocaleTimeString(), qps: metricsData.total_requests }];
        return {
          ...prev,
          nodesCount: formattedNodes.filter(n => n.status === 'UP').length,
          qps: metricsData.total_requests, // Note: This is total, maybe calculate rate later
          latency: Math.round(metricsData.avg_latency),
          history: newHistory
        };
      });
    } catch (e) {
      console.error("Failed to fetch state", e);
    }
  };

  const triggerChaos = async () => {
    try {
      await fetch('http://localhost:8000/chaos/kill', { method: 'POST' });
      fetchState();
    } catch (e) {
      console.error("Chaos failed", e);
    }
  };

  useEffect(() => {
    fetchState();
    const interval = setInterval(fetchState, 2000);
    return () => clearInterval(interval);
  }, []);

  // Traffic Simulation is now handled by the user/external calls
  // but we can still simulate "request pulses" based on activity
  useEffect(() => {
    const stream = setInterval(() => {
      // Logic for showing pulses based on real activity could be added here
      // For now, we'll keep a slower pulse generator for visual effect
    }, 2000);
    return () => clearInterval(stream);
  }, [nodes]);

  return (
    <div className="flex flex-col h-full overflow-hidden text-gray-200">
      {/* Header */}
      <header className="flex items-center justify-between p-6 border-b border-white/5 bg-black/40 backdrop-blur-md">
        <div className="flex items-center gap-3">
          <div className="p-2 bg-gradient-to-br from-purple-600 to-cyan-500 rounded-lg">
            <ShieldCheck className="text-white" size={24} />
          </div>
          <div>
            <h1 className="text-xl font-bold tracking-tight glow-text uppercase">SynapseDB</h1>
            <p className="text-[10px] text-gray-500 font-mono">DISTRIBUTED KV ENGINE V1.0</p>
          </div>
        </div>
        
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/20">
            <div className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse" />
            <span className="text-xs font-semibold text-emerald-500">SYSTEM HEALTHY</span>
          </div>
          <button 
            onClick={triggerChaos}
            className="cyber-button danger flex items-center gap-2 text-sm"
          >
            <Skull size={16} />
            Chaos Mode
          </button>
        </div>
      </header>

      {/* Main Content */}
      <main className="flex-1 flex overflow-hidden">
        {/* Left: Visualizer */}
        <section className="flex-[3] relative border-r border-white/5">
          <div className="absolute inset-0 opacity-20 pointer-events-none" 
               style={{ backgroundImage: 'radial-gradient(var(--accent-purple) 0.5px, transparent 0.5px)', backgroundSize: '30px 30px' }} />
          <ClusterGraph nodes={nodes} requests={requests} />
          
          <div className="absolute bottom-6 left-6 p-4 glass-panel max-w-xs">
            <h4 className="text-xs font-bold uppercase mb-2 flex items-center gap-2 text-yellow-500">
              <AlertTriangle size={14} /> System Alerts
            </h4>
            <div className="text-[11px] font-mono text-gray-400">
              [17:23:01] RING_REBALANCE_COMPLETED<br/>
              [17:23:15] NODE_HEALTH_CHECK_OK<br/>
              [17:24:02] REPLICATION_FACTOR: 3x
            </div>
          </div>
        </section>

        {/* Right: Stats */}
        <aside className="flex-[2] bg-black/20 overflow-y-auto">
          <Dashboard stats={stats} />
        </aside>
      </main>
    </div>
  );
}

export default App;
