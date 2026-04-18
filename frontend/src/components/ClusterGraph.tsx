import React, { useEffect, useRef } from 'react';
import * as d3 from 'd3';

interface Node {
  id: string;
  addr: string;
  status: 'UP' | 'DOWN' | 'SYNCING';
  x?: number;
  y?: number;
}

interface ClusterGraphProps {
  nodes: Node[];
  requests: { from: string; to: string; id: string }[];
}

const ClusterGraph: React.FC<ClusterGraphProps> = ({ nodes, requests }) => {
  const svgRef = useRef<SVGSVGElement>(null);

  useEffect(() => {
    if (!svgRef.current) return;

    const width = 600;
    const height = 600;
    const radius = 200;

    const svg = d3.select(svgRef.current)
      .attr('width', width)
      .attr('height', height);

    svg.selectAll('*').remove();

    const g = svg.append('g')
      .attr('transform', `translate(${width / 2}, ${height / 2})`);

    // Draw the Ring
    g.append('circle')
      .attr('r', radius)
      .attr('fill', 'none')
      .attr('stroke', 'rgba(0, 242, 255, 0.1)')
      .attr('stroke-width', 2)
      .attr('stroke-dasharray', '5,5');

    // Draw Nodes
    const nodesG = g.selectAll('.node')
      .data(nodes)
      .enter()
      .append('g')
      .attr('class', 'node')
      .attr('transform', (d, i) => {
        const angle = (i / nodes.length) * 2 * Math.PI;
        d.x = radius * Math.cos(angle);
        d.y = radius * Math.sin(angle);
        return `translate(${d.x}, ${d.y})`;
      });

    nodesG.append('circle')
      .attr('r', 15)
      .attr('fill', d => d.status === 'UP' ? '#00ff88' : d.status === 'DOWN' ? '#ff3e3e' : '#f2ff00')
      .attr('filter', 'drop-shadow(0 0 8px currentColor)');

    nodesG.append('text')
      .attr('dy', 30)
      .attr('text-anchor', 'middle')
      .attr('fill', 'white')
      .attr('font-size', '12px')
      .text(d => d.addr);

    // Draw Gateway (Center)
    const gateway = g.append('g')
      .attr('class', 'gateway');

    gateway.append('circle')
      .attr('r', 25)
      .attr('fill', '#8e2de2')
      .attr('filter', 'drop-shadow(0 0 15px #8e2de2)');

    gateway.append('text')
      .attr('dy', 5)
      .attr('text-anchor', 'middle')
      .attr('fill', 'white')
      .attr('font-weight', 'bold')
      .text('SYNAPSE');

  }, [nodes]);

  useEffect(() => {
    if (!svgRef.current) return;
    const g = d3.select(svgRef.current).select('g');

    // Animate Requests
    requests.forEach(req => {
      const target = nodes.find(n => n.addr === req.to);
      if (!target) return;

      const pulse = g.append('circle')
        .attr('r', 4)
        .attr('fill', '#00f2ff')
        .attr('filter', 'drop-shadow(0 0 5px #00f2ff)');

      pulse.transition()
        .duration(600)
        .attr('transform', `translate(${target.x}, ${target.y})`)
        .remove();
    });
  }, [requests]);

  return (
    <div className="flex items-center justify-center h-full w-full">
      <svg ref={svgRef}></svg>
    </div>
  );
};

export default ClusterGraph;
