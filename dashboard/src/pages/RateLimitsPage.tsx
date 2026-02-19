import { useEffect, useState } from "react";
import { getAdaptiveBaselines, Baseline } from "../lib/api";
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer } from "recharts";

export default function RateLimitsPage() {
  const [baselines, setBaselines] = useState<Baseline[]>([]);

  useEffect(() => {
    getAdaptiveBaselines().then(setBaselines).catch(() => {});
  }, []);

  const chartData = baselines.map((b) => ({
    consumer: b.consumer_id.slice(0, 8),
    baseline: b.request_count,
    limit: Math.round(b.request_count + 1.5 * b.stddev_count),
  }));

  return (
    <div>
      <h1>Adaptive Rate Limits</h1>
      <p className="subtitle">Per-consumer learned baselines and dynamic limits</p>

      {baselines.length > 0 && (
        <div className="card mb-4">
          <h2>Baseline vs Limit (req/min)</h2>
          <ResponsiveContainer width="100%" height={300}>
            <BarChart data={chartData}>
              <XAxis dataKey="consumer" tick={{ fill: "#737373", fontSize: 12 }} />
              <YAxis tick={{ fill: "#737373", fontSize: 12 }} />
              <Tooltip contentStyle={{ background: "#141414", border: "1px solid #262626", borderRadius: 6, color: "#e5e5e5" }} />
              <Bar dataKey="baseline" fill="#3b82f6" name="Baseline" radius={[4, 4, 0, 0]} />
              <Bar dataKey="limit" fill="rgba(59,130,246,0.3)" name="Adaptive Limit" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}

      <div className="card">
        {baselines.length === 0 ? (
          <p className="empty">No baselines learned yet. The adaptive learner needs traffic data to compute per-consumer baselines.</p>
        ) : (
          <table className="table">
            <thead>
              <tr><th>Consumer</th><th>Avg RPM</th><th>Std Dev</th><th>Adaptive Limit</th><th>Avg Latency</th><th>Error Rate</th></tr>
            </thead>
            <tbody>
              {baselines.map((b) => (
                <tr key={b.consumer_id}>
                  <td className="mono">{b.consumer_id.slice(0, 12)}...</td>
                  <td>{b.request_count}</td>
                  <td>{b.stddev_count.toFixed(1)}</td>
                  <td>{Math.round(b.request_count + 1.5 * b.stddev_count)}</td>
                  <td>{b.avg_latency.toFixed(1)}ms</td>
                  <td>{(b.error_rate * 100).toFixed(1)}%</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
