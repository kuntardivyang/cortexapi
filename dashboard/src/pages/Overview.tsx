import { useEffect, useState } from "react";
import { getOverview, getTimeseries, AnalyticsOverview, TimeseriesPoint } from "../lib/api";
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer } from "recharts";

export default function Overview() {
  const [stats, setStats] = useState<AnalyticsOverview | null>(null);
  const [series, setSeries] = useState<TimeseriesPoint[]>([]);

  useEffect(() => {
    getOverview().then(setStats).catch(() => {});
    getTimeseries().then(setSeries).catch(() => {});
  }, []);

  return (
    <div>
      <h1>Overview</h1>
      <p className="subtitle">Real-time gateway analytics</p>

      <div className="stat-grid">
        <div className="card">
          <div className="stat-label">Total Requests</div>
          <div className="stat-value">{stats?.total_requests?.toLocaleString() ?? "—"}</div>
        </div>
        <div className="card">
          <div className="stat-label">Error Rate</div>
          <div className="stat-value">{stats ? `${(stats.error_rate * 100).toFixed(1)}%` : "—"}</div>
        </div>
        <div className="card">
          <div className="stat-label">Avg Latency</div>
          <div className="stat-value">{stats ? `${stats.avg_latency_ms.toFixed(1)}ms` : "—"}</div>
        </div>
        <div className="card">
          <div className="stat-label">P95 Latency</div>
          <div className="stat-value">{stats ? `${stats.p95_latency_ms.toFixed(1)}ms` : "—"}</div>
        </div>
      </div>

      <div className="card">
        <h2>Request Volume</h2>
        {series.length > 0 ? (
          <ResponsiveContainer width="100%" height={300}>
            <AreaChart data={series}>
              <XAxis dataKey="bucket" tick={{ fill: "#737373", fontSize: 12 }} tickFormatter={(v) => new Date(v).toLocaleTimeString()} />
              <YAxis tick={{ fill: "#737373", fontSize: 12 }} />
              <Tooltip contentStyle={{ background: "#141414", border: "1px solid #262626", borderRadius: 6, color: "#e5e5e5" }} />
              <Area type="monotone" dataKey="request_count" stroke="#3b82f6" fill="rgba(59,130,246,0.2)" name="Requests" />
              <Area type="monotone" dataKey="error_count" stroke="#ef4444" fill="rgba(239,68,68,0.1)" name="Errors" />
            </AreaChart>
          </ResponsiveContainer>
        ) : (
          <p className="empty">No data yet. Add routes and send traffic to see analytics.</p>
        )}
      </div>
    </div>
  );
}
