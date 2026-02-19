import { useEffect, useState } from "react";
import { getTimeseries, TimeseriesPoint } from "../lib/api";
import { LineChart, Line, XAxis, YAxis, Tooltip, ResponsiveContainer } from "recharts";

export default function AnalyticsPage() {
  const [series, setSeries] = useState<TimeseriesPoint[]>([]);

  useEffect(() => {
    getTimeseries().then(setSeries).catch(() => {});
  }, []);

  return (
    <div>
      <h1>Analytics</h1>
      <p className="subtitle">Deep-dive into traffic patterns</p>

      <div className="card mb-4">
        <h2>Request Volume</h2>
        {series.length > 0 ? (
          <ResponsiveContainer width="100%" height={250}>
            <LineChart data={series}>
              <XAxis dataKey="bucket" tick={{ fill: "#737373", fontSize: 12 }} tickFormatter={(v) => new Date(v).toLocaleTimeString()} />
              <YAxis tick={{ fill: "#737373", fontSize: 12 }} />
              <Tooltip contentStyle={{ background: "#141414", border: "1px solid #262626", borderRadius: 6, color: "#e5e5e5" }} />
              <Line type="monotone" dataKey="request_count" stroke="#3b82f6" dot={false} name="Requests" />
            </LineChart>
          </ResponsiveContainer>
        ) : <p className="empty">No data yet.</p>}
      </div>

      <div className="card mb-4">
        <h2>Latency (ms)</h2>
        {series.length > 0 ? (
          <ResponsiveContainer width="100%" height={250}>
            <LineChart data={series}>
              <XAxis dataKey="bucket" tick={{ fill: "#737373", fontSize: 12 }} tickFormatter={(v) => new Date(v).toLocaleTimeString()} />
              <YAxis tick={{ fill: "#737373", fontSize: 12 }} />
              <Tooltip contentStyle={{ background: "#141414", border: "1px solid #262626", borderRadius: 6, color: "#e5e5e5" }} />
              <Line type="monotone" dataKey="avg_latency_ms" stroke="#f59e0b" dot={false} name="Avg Latency" />
            </LineChart>
          </ResponsiveContainer>
        ) : <p className="empty">No data yet.</p>}
      </div>

      <div className="card">
        <h2>Errors</h2>
        {series.length > 0 ? (
          <ResponsiveContainer width="100%" height={250}>
            <LineChart data={series}>
              <XAxis dataKey="bucket" tick={{ fill: "#737373", fontSize: 12 }} tickFormatter={(v) => new Date(v).toLocaleTimeString()} />
              <YAxis tick={{ fill: "#737373", fontSize: 12 }} />
              <Tooltip contentStyle={{ background: "#141414", border: "1px solid #262626", borderRadius: 6, color: "#e5e5e5" }} />
              <Line type="monotone" dataKey="error_count" stroke="#ef4444" dot={false} name="Errors" />
            </LineChart>
          </ResponsiveContainer>
        ) : <p className="empty">No data yet.</p>}
      </div>
    </div>
  );
}
