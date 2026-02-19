import { useEffect, useState } from "react";
import { getAnomalies, AnomalyEvent } from "../lib/api";

export default function AnomaliesPage() {
  const [events, setEvents] = useState<AnomalyEvent[]>([]);

  useEffect(() => {
    getAnomalies().then(setEvents).catch(() => {});
  }, []);

  const typeColor = (t: string) => {
    switch (t) {
      case "traffic_spike": return "badge-warning";
      case "error_surge": return "badge-danger";
      case "latency_anomaly": return "badge-warning";
      default: return "";
    }
  };

  return (
    <div>
      <h1>Anomalies</h1>
      <p className="subtitle">AI-detected traffic anomalies</p>

      <div className="card">
        {events.length === 0 ? (
          <p className="empty">No anomalies detected. The Isolation Forest monitors traffic patterns and alerts when something unusual happens.</p>
        ) : (
          <table className="table">
            <thead>
              <tr><th>Time</th><th>Type</th><th>Route</th><th>Score</th></tr>
            </thead>
            <tbody>
              {events.map((e, i) => (
                <tr key={i}>
                  <td>{new Date(e.timestamp).toLocaleString()}</td>
                  <td><span className={`badge ${typeColor(e.anomaly_type)}`}>{e.anomaly_type}</span></td>
                  <td className="mono">{e.route_id || "global"}</td>
                  <td>{(e.score * 100).toFixed(0)}%</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
