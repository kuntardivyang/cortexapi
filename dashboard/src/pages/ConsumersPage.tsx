import { useEffect, useState } from "react";
import { listConsumers, createConsumer, deleteConsumer, Consumer } from "../lib/api";

export default function ConsumersPage() {
  const [consumers, setConsumers] = useState<Consumer[]>([]);
  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState("");
  const [newKey, setNewKey] = useState("");

  const load = () => listConsumers().then(setConsumers).catch(() => {});
  useEffect(() => { load(); }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await createConsumer({ name });
    setNewKey(res.api_key);
    setName("");
    setShowForm(false);
    load();
  };

  const handleDelete = async (id: string) => {
    if (!confirm("Delete this consumer?")) return;
    await deleteConsumer(id);
    load();
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1>Consumers</h1>
          <p className="subtitle">Manage API consumers and keys</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowForm(!showForm)}>
          {showForm ? "Cancel" : "Add Consumer"}
        </button>
      </div>

      {newKey && (
        <div className="card mb-4" style={{ borderColor: "var(--success)" }}>
          <p style={{ color: "var(--success)", fontWeight: 600, marginBottom: "0.5rem" }}>API Key Created — Save it now!</p>
          <code className="mono" style={{ wordBreak: "break-all" }}>{newKey}</code>
          <button className="btn btn-sm" style={{ marginLeft: "1rem" }} onClick={() => { navigator.clipboard.writeText(newKey); }}>Copy</button>
          <button className="btn btn-sm" style={{ marginLeft: "0.5rem" }} onClick={() => setNewKey("")}>Dismiss</button>
        </div>
      )}

      {showForm && (
        <form onSubmit={handleCreate} className="card mb-4">
          <div className="form-group">
            <label>Consumer Name</label>
            <input className="input" placeholder="my-service" value={name} onChange={(e) => setName(e.target.value)} required />
          </div>
          <button className="btn btn-primary" type="submit">Create Consumer</button>
        </form>
      )}

      <div className="card">
        {consumers.length === 0 ? (
          <p className="empty">No consumers yet.</p>
        ) : (
          <table className="table">
            <thead>
              <tr><th>Name</th><th>Rate Limit</th><th>Created</th><th></th></tr>
            </thead>
            <tbody>
              {consumers.map((c) => (
                <tr key={c.id}>
                  <td>{c.name}</td>
                  <td>{c.rate_limit || "Adaptive"}</td>
                  <td>{new Date(c.created_at).toLocaleDateString()}</td>
                  <td><button className="btn btn-danger btn-sm" onClick={() => handleDelete(c.id)}>Delete</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
