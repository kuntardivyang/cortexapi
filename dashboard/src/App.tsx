import { BrowserRouter, Routes, Route, NavLink } from "react-router-dom";
import Overview from "./pages/Overview";
import RoutesPage from "./pages/RoutesPage";
import ConsumersPage from "./pages/ConsumersPage";
import AnalyticsPage from "./pages/AnalyticsPage";
import AnomaliesPage from "./pages/AnomaliesPage";
import RateLimitsPage from "./pages/RateLimitsPage";
import "./App.css";

const navItems = [
  { to: "/", label: "Overview" },
  { to: "/routes", label: "Routes" },
  { to: "/consumers", label: "Consumers" },
  { to: "/analytics", label: "Analytics" },
  { to: "/anomalies", label: "Anomalies" },
  { to: "/rate-limits", label: "Rate Limits" },
];

export default function App() {
  return (
    <BrowserRouter>
      <div className="app">
        <aside className="sidebar">
          <div className="logo">
            <span className="logo-icon">CX</span>
            <span>CortexAPI</span>
          </div>
          <nav>
            {navItems.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.to === "/"}
                className={({ isActive }) => `nav-link ${isActive ? "active" : ""}`}
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
        </aside>
        <main className="content">
          <Routes>
            <Route path="/" element={<Overview />} />
            <Route path="/routes" element={<RoutesPage />} />
            <Route path="/consumers" element={<ConsumersPage />} />
            <Route path="/analytics" element={<AnalyticsPage />} />
            <Route path="/anomalies" element={<AnomaliesPage />} />
            <Route path="/rate-limits" element={<RateLimitsPage />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  );
}
