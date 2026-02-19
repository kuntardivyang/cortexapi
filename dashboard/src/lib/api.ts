const API_URL = import.meta.env.VITE_API_URL || "http://localhost:9090";

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...((options.headers as Record<string, string>) || {}),
  };

  // Basic auth from env
  const user = import.meta.env.VITE_ADMIN_USER || "admin";
  const pass = import.meta.env.VITE_ADMIN_PASS || "changeme";
  headers["Authorization"] = `Basic ${btoa(`${user}:${pass}`)}`;

  const res = await fetch(`${API_URL}${path}`, { ...options, headers });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `Request failed: ${res.status}`);
  }
  if (res.status === 204) return {} as T;
  return res.json();
}

// Routes
export const listRoutes = () => request<Route[]>("/admin/routes");
export const createRoute = (data: Partial<Route>) =>
  request<Route>("/admin/routes", { method: "POST", body: JSON.stringify(data) });
export const deleteRoute = (id: string) =>
  request<void>(`/admin/routes/${id}`, { method: "DELETE" });

// Consumers
export const listConsumers = () => request<Consumer[]>("/admin/consumers");
export const createConsumer = (data: { name: string; rate_limit?: number }) =>
  request<{ id: string; api_key: string }>("/admin/consumers", { method: "POST", body: JSON.stringify(data) });
export const deleteConsumer = (id: string) =>
  request<void>(`/admin/consumers/${id}`, { method: "DELETE" });

// Analytics
export const getOverview = (from?: string, to?: string) => {
  const params = new URLSearchParams();
  if (from) params.set("from", from);
  if (to) params.set("to", to);
  return request<AnalyticsOverview>(`/admin/analytics/overview?${params}`);
};
export const getTimeseries = (from?: string, to?: string, bucket?: number) => {
  const params = new URLSearchParams();
  if (from) params.set("from", from);
  if (to) params.set("to", to);
  if (bucket) params.set("bucket_minutes", String(bucket));
  return request<TimeseriesPoint[]>(`/admin/analytics/timeseries?${params}`);
};

// AI
export const getAnomalies = () => request<AnomalyEvent[]>("/admin/anomalies");
export const getAdaptiveBaselines = () => request<Baseline[]>("/admin/rate-limits/adaptive");
export const getOpenAPISpec = () => request<object>("/admin/docs/openapi");

// Types
export interface Route {
  id: string;
  path: string;
  method: string;
  upstream: string;
  middleware: unknown[];
  strip_path: boolean;
  timeout_ms: number;
  retries: number;
  created_at: string;
  updated_at: string;
}

export interface Consumer {
  id: string;
  name: string;
  rate_limit: number;
  created_at: string;
}

export interface AnalyticsOverview {
  total_requests: number;
  error_rate: number;
  avg_latency_ms: number;
  p95_latency_ms: number;
}

export interface TimeseriesPoint {
  bucket: string;
  request_count: number;
  error_count: number;
  avg_latency_ms: number;
}

export interface AnomalyEvent {
  timestamp: string;
  route_id: string;
  anomaly_type: string;
  score: number;
  details: string;
}

export interface Baseline {
  consumer_id: string;
  route_id: string;
  request_count: number;
  avg_latency: number;
  error_rate: number;
  stddev_count: number;
}
