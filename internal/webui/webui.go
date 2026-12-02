package webui

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Jundev66/biz-harness/internal/applier"
	"github.com/Jundev66/biz-harness/internal/detector"
	"github.com/Jundev66/biz-harness/internal/manifest"
)

type stateResponse struct {
	ProjectDir string                   `json:"project_dir"`
	Stacks     []manifest.StackManifest `json:"stacks"`
	Detected   []string                 `json:"detected"`
}

type applyRequest struct {
	ProjectDir string   `json:"project_dir"`
	Stacks     []string `json:"stacks"`
	Targets    []string `json:"targets"`
	ExcludeGit bool     `json:"exclude_git"`
}

type applyResponse struct {
	AgentsApplied []string `json:"agents_applied"`
	SkillsApplied []string `json:"skills_applied"`
	RulesApplied  []string `json:"rules_applied"`
	FilesCount    int      `json:"files_count"`
	ProjectDir    string   `json:"project_dir"`
	Error         string   `json:"error,omitempty"`
}

func Serve(cat *manifest.Catalog, projectDir string, port int) error {
	absProject, err := filepath.Abs(projectDir)
	if err != nil {
		absProject = projectDir
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(indexHTML))
	})

	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		proj := r.URL.Query().Get("project")
		if proj == "" {
			proj = absProject
		}
		var allStacks []manifest.StackManifest
		for _, name := range cat.Order {
			allStacks = append(allStacks, cat.Stacks[name])
		}
		detected, err := detector.Detect(proj, allStacks)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stateResponse{
			ProjectDir: proj,
			Stacks:     allStacks,
			Detected:   detected,
		})
	})

	mux.HandleFunc("POST /api/apply", func(w http.ResponseWriter, r *http.Request) {
		var req applyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(applyResponse{Error: err.Error()})
			return
		}
		if req.ProjectDir == "" {
			req.ProjectDir = absProject
		}
		resolved, _, err := cat.Resolve(req.Stacks, false)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(applyResponse{Error: err.Error()})
			return
		}
		targets, err := applier.ParseTargets(strings.Join(req.Targets, ","))
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(applyResponse{Error: err.Error()})
			return
		}

		res, err := applier.Apply(cat, applier.Options{
			ProjectDir: req.ProjectDir,
			Stacks:     resolved,
			Targets:    targets,
			ExcludeGit: req.ExcludeGit,
		})
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(applyResponse{Error: err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(applyResponse{
			AgentsApplied: res.AgentsApplied,
			SkillsApplied: res.SkillsApplied,
			RulesApplied:  res.RulesApplied,
			FilesCount:    len(res.FilesWritten),
			ProjectDir:    req.ProjectDir,
		})
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	fmt.Printf("biz-harness Web UI running at http://%s\n", addr)
	return http.Serve(ln, mux)
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>biz-harness â€” Visual Stack Selector</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #0f1117;
      --card: #171a23;
      --border: #2a2f3d;
      --text: #e6e8ef;
      --muted: #9aa3b2;
      --accent: #6366f1;
      --green: #22c55e;
      --amber: #f59e0b;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: system-ui, -apple-system, sans-serif;
      background: var(--bg);
      color: var(--text);
      line-height: 1.5;
    }
    main { max-width: 960px; margin: 2rem auto; padding: 0 1.25rem; }
    h1 { margin: 0 0 0.25rem; font-size: 1.6rem; }
    .subtitle { color: var(--muted); margin: 0 0 1.5rem; }
    .card {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 1rem 1.25rem;
      margin-bottom: 1.25rem;
    }
    .card h2 { margin: 0 0 0.75rem; font-size: 1.05rem; }
    .pill-row { display: flex; flex-wrap: wrap; gap: 0.45rem; }
    .pill {
      font-size: 0.78rem;
      padding: 0.2rem 0.55rem;
      border-radius: 999px;
      background: #202534;
      border: 1px solid var(--border);
      color: var(--text);
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(275px, 1fr));
      gap: 0.75rem;
    }
    .stack-item {
      display: flex;
      gap: 0.65rem;
      align-items: flex-start;
      padding: 0.75rem;
      border: 1px solid var(--border);
      border-radius: 8px;
      cursor: pointer;
      background: #12151d;
    }
    .stack-item:has(input:checked) {
      border-color: var(--accent);
      background: #1a1e2e;
    }
    .stack-name { font-weight: 600; }
    .stack-desc { font-size: 0.82rem; color: var(--muted); margin-top: 0.2rem; }
    .badge {
      font-size: 0.68rem;
      font-weight: 700;
      padding: 0.1rem 0.4rem;
      border-radius: 4px;
      margin-left: 0.35rem;
      text-transform: uppercase;
    }
    .badge-det { background: rgba(34, 197, 94, 0.15); color: var(--green); }
    .badge-rec { background: rgba(245, 158, 11, 0.15); color: var(--amber); }
    .row { display: flex; gap: 0.75rem; flex-wrap: wrap; align-items: center; }
    input[type="text"] {
      flex: 1;
      min-width: 240px;
      padding: 0.55rem 0.75rem;
      border-radius: 6px;
      border: 1px solid var(--border);
      background: #0b0d12;
      color: var(--text);
    }
    button {
      padding: 0.6rem 1.15rem;
      border-radius: 6px;
      border: none;
      background: var(--accent);
      color: white;
      font-weight: 600;
      cursor: pointer;
    }
    button.secondary { background: #262b38; }
    #apply-result { white-space: pre-wrap; font-size: 0.9rem; }
  </style>
</head>
<body>
  <main>
    <h1>biz-harness â€” Visual Stack Selector</h1>
    <p class="subtitle">Select the technologies for your project. Architecture, CodelyTV testing, and security are always included by default.</p>

    <section class="card" aria-label="Included by default">
      <h2>Included by Default (Base Harness â€” Always Active)</h2>
      <div class="pill-row">
        <span class="pill">Hexagonal / DDD Architecture</span>
        <span class="pill">CodelyTV Unit &amp; Integration Testing</span>
        <span class="pill">Playwright Adversarial QA</span>
        <span class="pill">cybersecurity-auditor (OWASP)</span>
        <span class="pill">auth-multitenant-specialist (JWT/RBAC)</span>
        <span class="pill">data-opsec-specialist</span>
        <span class="pill">domain-analyst</span>
        <span class="pill">api-documenter (OpenAPI 3.1 / Swagger)</span>
        <span class="pill">ai-specialist</span>
      </div>
    </section>

    <section class="card">
      <h2>Target Project</h2>
      <div class="row">
        <input id="project-dir" type="text" aria-label="Target project path" />
        <button id="reload-btn" type="button" class="secondary">Detect Stacks</button>
      </div>
    </section>

    <section class="card">
      <h2>Selectable Technologies (Backend, Frontend, Data &amp; Integrations)</h2>
      <div id="stacks-grid" class="grid"></div>
    </section>

    <section class="card">
      <h2>Targets &amp; Git</h2>
      <div class="row">
        <label><input type="checkbox" name="target" value="antigravity" checked /> Antigravity (.agents/)</label>
        <label><input type="checkbox" name="target" value="claude" checked /> Claude Code (.claude/)</label>
        <label><input type="checkbox" name="target" value="opencode" checked /> OpenCode (.opencode/)</label>
        <label><input type="checkbox" id="exclude-git" /> Exclude from .git/info/exclude</label>
      </div>
      <div style="margin-top: 1rem;">
        <button id="apply-btn" type="button">Apply Harness</button>
      </div>
    </section>

    <section id="result-card" class="card" style="display:none;" role="status">
      <h2>Result</h2>
      <div id="apply-result"></div>
    </section>
  </main>

  <script>
    let state = { project_dir: "", stacks: [], detected: [] };
    let selected = new Set();

    async function loadState(projectOverride) {
      const q = projectOverride ? "?project=" + encodeURIComponent(projectOverride) : "";
      const res = await fetch("/api/state" + q);
      state = await res.json();
      document.getElementById("project-dir").value = state.project_dir;
      if (selected.size === 0 || projectOverride) {
        selected = new Set(state.detected || []);
      }
      renderStacks();
    }

    function getRecommendedSet() {
      const rec = new Set();
      for (const s of state.stacks) {
        if (selected.has(s.name) && Array.isArray(s.recommends)) {
          for (const r of s.recommends) rec.add(r);
        }
      }
      return rec;
    }

    function renderStacks() {
      const grid = document.getElementById("stacks-grid");
      grid.innerHTML = "";
      const det = new Set(state.detected || []);
      const rec = getRecommendedSet();

      for (const s of state.stacks) {
        const label = document.createElement("label");
        label.className = "stack-item";
        label.setAttribute("data-stack", s.name);

        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.value = s.name;
        cb.checked = selected.has(s.name);
        cb.addEventListener("change", () => {
          if (cb.checked) selected.add(s.name);
          else selected.delete(s.name);
          renderStacks();
        });

        const info = document.createElement("div");
        const title = document.createElement("div");
        title.className = "stack-name";
        title.textContent = s.name + " [" + s.category + "]";

        if (det.has(s.name)) {
          const b = document.createElement("span");
          b.className = "badge badge-det";
          b.textContent = "Detected";
          title.appendChild(b);
        }
        if (rec.has(s.name) && !selected.has(s.name)) {
          const b = document.createElement("span");
          b.className = "badge badge-rec";
          b.textContent = "Recommended";
          title.appendChild(b);
        }

        const desc = document.createElement("div");
        desc.className = "stack-desc";
        desc.textContent = s.description;

        info.appendChild(title);
        info.appendChild(desc);
        label.appendChild(cb);
        label.appendChild(info);
        grid.appendChild(label);
      }
    }

    document.getElementById("reload-btn").addEventListener("click", () => {
      loadState(document.getElementById("project-dir").value);
    });

    document.getElementById("apply-btn").addEventListener("click", async () => {
      const targets = Array.from(document.querySelectorAll('input[name="target"]:checked')).map(el => el.value);
      const payload = {
        project_dir: document.getElementById("project-dir").value,
        stacks: Array.from(selected),
        targets,
        exclude_git: document.getElementById("exclude-git").checked
      };
      const res = await fetch("/api/apply", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload)
      });
      const data = await res.json();
      const card = document.getElementById("result-card");
      const out = document.getElementById("apply-result");
      card.style.display = "block";
      if (data.error) {
        out.textContent = "Error: " + data.error;
        return;
      }
      out.textContent =
        "Applied to " + data.project_dir + "\n" +
        "Files written: " + data.files_count + "\n" +
        "Subagents: " + (data.agents_applied || []).join(", ") + "\n" +
        "Skills: " + (data.skills_applied || []).join(", ") + "\n" +
        "Rules: " + (data.rules_applied || []).join(", ");
    });

    loadState();
  </script>
</body>
</html>`
