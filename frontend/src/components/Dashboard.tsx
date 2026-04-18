import React from 'react';
import { Activity, Zap, Cpu, Server } from 'lucide-react';
import { LineChart, Line, ResponsiveContainer, YAxis, XAxis, Tooltip } from 'recharts';

interface DashboardProps {
  stats: {
    qps: number;
    latency: number;
    nodesCount: number;
    history: { time: string; qps: number }[];
  };
}

const StatCard = ({ title, value, unit, icon: Icon, color }: any) => (
  <div className="glass-panel p-4 flex flex-col gap-2 min-w-[160px]">
    <div className="flex items-center justify-between text-gray-400">
      <span className="text-xs font-semibold uppercase">{title}</span>
      <Icon size={16} className={color} />
    </div>
    <div className="flex items-baseline gap-1">
      <span className="text-2xl font-bold font-mono">{value}</span>
      <span className="text-xs text-gray-500">{unit}</span>
    </div>
  </div>
);

const Dashboard: React.FC<DashboardProps> = ({ stats }) => {
  return (
    <div className="flex flex-col gap-6 p-6 h-full">
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard title="Operations" value={stats.qps} unit="qps" icon={Zap} color="text-yellow-400" />
        <StatCard title="Avg Latency" value={stats.latency} unit="ms" icon={Activity} color="text-cyan-400" />
        <StatCard title="Active Nodes" value={stats.nodesCount} unit="nodes" icon={Server} color="text-emerald-400" />
        <StatCard title="CPU Load" value="12" unit="%" icon={Cpu} color="text-purple-400" />
      </div>

      <div className="flex-1 glass-panel p-4 min-h-[200px]">
        <h3 className="text-xs font-semibold text-gray-400 uppercase mb-4">Traffic Throughput</h3>
        <ResponsiveContainer width="100%" height="100%">
          <LineChart data={stats.history}>
            <XAxis dataKey="time" hide />
            <YAxis hide domain={['auto', 'auto']} />
            <Tooltip 
              contentStyle={{ background: '#141419', border: '1px solid #333', fontSize: '12px' }}
              itemStyle={{ color: '#00f2ff' }}
            />
            <Line 
              type="monotone" 
              dataKey="qps" 
              stroke="#00f2ff" 
              strokeWidth={2} 
              dot={false}
              isAnimationActive={false}
            />
          </LineChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};

export default Dashboard;
