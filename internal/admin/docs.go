package admin

import (
	"encoding/json"
	"net/http"

	"github.com/kuntardivyang/cortexapi/internal/ai/autodoc"
)

type DocsHandler struct {
	generator *autodoc.Generator
}

func NewDocsHandler(g *autodoc.Generator) *DocsHandler {
	return &DocsHandler{generator: g}
}

func (h *DocsHandler) GetOpenAPI(w http.ResponseWriter, r *http.Request) {
	spec, err := h.generator.Generate()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	data, err := spec.ToJSON()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *DocsHandler) Regenerate(w http.ResponseWriter, r *http.Request) {
	spec, err := h.generator.Generate()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	data, err := spec.ToJSON()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *DocsHandler) GetDocsPage(w http.ResponseWriter, r *http.Request) {
	spec, err := h.generator.Generate()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	specJSON, _ := json.Marshal(spec)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>API Documentation — CortexAPI</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #0a0a0a; color: #e5e5e5; line-height: 1.6; }
    .container { max-width: 900px; margin: 0 auto; padding: 2rem; }
    h1 { font-size: 2rem; margin-bottom: 0.5rem; }
    .subtitle { color: #737373; margin-bottom: 2rem; }
    .endpoint { background: #171717; border: 1px solid #262626; border-radius: 8px; margin-bottom: 1rem; padding: 1rem 1.5rem; }
    .method { display: inline-block; padding: 2px 8px; border-radius: 4px; font-size: 0.75rem; font-weight: 700; margin-right: 0.5rem; }
    .GET { background: #065f46; color: #6ee7b7; }
    .POST { background: #1e3a5f; color: #93c5fd; }
    .PUT { background: #713f12; color: #fcd34d; }
    .DELETE { background: #7f1d1d; color: #fca5a5; }
    .path { font-family: monospace; font-size: 0.95rem; }
    .summary { color: #a3a3a3; font-size: 0.875rem; margin-top: 0.5rem; }
    pre { background: #0d0d0d; padding: 1rem; border-radius: 6px; overflow-x: auto; font-size: 0.8rem; margin-top: 0.5rem; }
  </style>
</head>
<body>
  <div class="container">
    <h1>API Documentation</h1>
    <p class="subtitle">Auto-generated from live traffic by CortexAPI</p>
    <div id="endpoints"></div>
  </div>
  <script>
    const spec = ` + string(specJSON) + `;
    const el = document.getElementById('endpoints');
    if (spec.paths) {
      Object.entries(spec.paths).forEach(([path, methods]) => {
        Object.entries(methods).forEach(([method, op]) => {
          const div = document.createElement('div');
          div.className = 'endpoint';
          div.innerHTML = '<span class="method ' + method.toUpperCase() + '">' + method.toUpperCase() + '</span><span class="path">' + path + '</span>' +
            (op.summary ? '<div class="summary">' + op.summary + '</div>' : '');
          el.appendChild(div);
        });
      });
    }
    if (!el.children.length) el.innerHTML = '<p style="color:#737373">No routes documented yet. Add routes and send traffic to generate docs automatically.</p>';
  </script>
</body>
</html>`))
}
