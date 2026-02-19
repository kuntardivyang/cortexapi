import { useEffect, useState } from "react";
import { listRoutes, createRoute, deleteRoute, Route } from "../lib/api";

export default function RoutesPage() {
  const [routes, setRoutes] = useState<Route[]>([]);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ path: "", method: "GET", upstream: "" });

  const load = () => listRoutes().then(setRoutes).catch(() => {});
  useEffect(() => { load(); }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    await createRoute(form);
    setForm({ path: "", method: "GET", upstream: "" });
    setShowForm(false);
    load();
  };

  const handleDelete = async (id: string) => {
    if (!confirm("Delete this route?")) return;
    await deleteRoute(id);
    load();
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1>Routes</h1>
          <p className="subtitle">Manage proxy routes</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowForm(!showForm)}>
          {showForm ? "Cancel" : "Add Route"}
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleCreate} className="card mb-4">
          <div className="flex gap-4">
            <div className="form-group" style={{ flex: 1 }}>
              <label>Method</label>
              <select className="input" value={form.method} onChange={(e) => setForm({ ...form, method: e.target.value })}>
                {["GET", "POST", "PUT", "DELETE", "PATCH"].map((m) => <option key={m}>{m}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ flex: 3 }}>
              <label>Path</label>
              <input className="input" placeholder="/api/users/:id" value={form.path} onChange={(e) => setForm({ ...form, path: e.target.value })} required />
            </div>
            <div className="form-group" style={{ flex: 3 }}>
              <label>Upstream</label>
              <input className="input" placeholder="http://localhost:3000" value={form.upstream} onChange={(e) => setForm({ ...form, upstream: e.target.value })} required />
            </div>
          </div>
          <button className="btn btn-primary" type="submit">Create Route</button>
        </form>
      )}

      <div className="card">
        {routes.length === 0 ? (
          <p className="empty">No routes configured. Add your first route to start proxying traffic.</p>
        ) : (
          <table className="table">
            <thead>
              <tr><th>Method</th><th>Path</th><th>Upstream</th><th>Timeout</th><th></th></tr>
            </thead>
            <tbody>
              {routes.map((r) => (
                <tr key={r.id}>
                  <td><span className={`badge badge-${r.method.toLowerCase()}`}>{r.method}</span></td>
                  <td className="mono">{r.path}</td>
                  <td className="mono">{r.upstream}</td>
                  <td>{r.timeout_ms}ms</td>
                  <td><button className="btn btn-danger btn-sm" onClick={() => handleDelete(r.id)}>Delete</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
