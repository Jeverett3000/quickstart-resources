package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type DashboardData struct {
	GeneratedAt string         `json:"generatedAt"`
	Assumptions []string       `json:"assumptions"`
	KPIs        []DashboardKPI `json:"kpis"`
	Trends      []TrendSeries  `json:"trends"`
	Breakdown   []BreakdownRow `json:"breakdown"`
}

type DashboardKPI struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Delta  string `json:"delta"`
	Status string `json:"status"`
}

type TrendSeries struct {
	Name   string    `json:"name"`
	Points []float64 `json:"points"`
}

type BreakdownRow struct {
	Entity string `json:"entity"`
	Value  string `json:"value"`
	Share  string `json:"share"`
	Notes  string `json:"notes"`
}

func RunDashboardServer(addr string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard", http.StatusTemporaryRedirect)
	})

	mux.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(dashboardHTML))
	})

	mux.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		data := fetchDashboardData(r.Context())
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(data); err != nil {
			http.Error(w, "failed to encode dashboard response", http.StatusInternalServerError)
		}
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Dashboard listening at %s", dashboardURL(addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("dashboard server failed: %w", err)
	}
	return nil
}

// TODO: Replace placeholder rows with real metrics/entities from your data source(s).
func fetchDashboardData(_ context.Context) DashboardData {
	return DashboardData{
		GeneratedAt: time.Now().Format(time.RFC3339),
		Assumptions: []string{
			"Metrics and entities were not specified, so this shell uses neutral placeholder metrics.",
			"API route /api/dashboard is the wiring point for production data integration.",
			"KPI cards, trend charts, and the breakdown table are intentionally schema-light for extension.",
		},
		KPIs: []DashboardKPI{
			{Name: "KPI A", Value: "0", Delta: "0.0%", Status: "TODO"},
			{Name: "KPI B", Value: "0", Delta: "0.0%", Status: "TODO"},
			{Name: "KPI C", Value: "0", Delta: "0.0%", Status: "TODO"},
			{Name: "KPI D", Value: "0", Delta: "0.0%", Status: "TODO"},
		},
		Trends: []TrendSeries{
			{Name: "Trend A (7 points)", Points: []float64{4, 5, 4, 6, 7, 6, 8}},
			{Name: "Trend B (7 points)", Points: []float64{8, 7, 7, 6, 5, 6, 5}},
		},
		Breakdown: []BreakdownRow{
			{Entity: "Entity 1", Value: "0", Share: "0%", Notes: "Replace with real segment"},
			{Entity: "Entity 2", Value: "0", Share: "0%", Notes: "Replace with real segment"},
			{Entity: "Entity 3", Value: "0", Share: "0%", Notes: "Replace with real segment"},
		},
	}
}

func dashboardURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "http://localhost" + addr + "/dashboard"
	}
	return "http://" + addr + "/dashboard"
}

const dashboardHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Dashboard Shell</title>
  <style>
    :root {
      --bg: #f8f9fb;
      --surface: #ffffff;
      --text: #1f2937;
      --muted: #6b7280;
      --accent: #0f766e;
      --line: #d1d5db;
      --warn: #92400e;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: "Avenir Next", "Segoe UI", sans-serif;
      color: var(--text);
      background: radial-gradient(circle at top right, #e6fffb, var(--bg) 50%);
    }
    .container {
      max-width: 1100px;
      margin: 0 auto;
      padding: 24px;
      display: grid;
      gap: 20px;
    }
    .panel {
      background: var(--surface);
      border: 1px solid var(--line);
      border-radius: 12px;
      padding: 18px;
    }
    h1, h2 { margin: 0 0 10px; }
    p { margin: 0; }
    .muted { color: var(--muted); }
    .assumptions {
      border-left: 4px solid var(--warn);
      background: #fffbeb;
    }
    .assumptions ul {
      margin: 8px 0 0;
      padding-left: 18px;
    }
    .kpi-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
      gap: 12px;
    }
    .kpi {
      border: 1px solid var(--line);
      border-radius: 10px;
      padding: 12px;
      background: #fcfcfd;
    }
    .kpi .name {
      font-size: 13px;
      color: var(--muted);
      margin-bottom: 8px;
    }
    .kpi .value {
      font-size: 28px;
      font-weight: 700;
      margin-bottom: 6px;
    }
    .kpi .meta {
      font-size: 12px;
      color: var(--muted);
    }
    .trend-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
      gap: 12px;
    }
    .trend {
      border: 1px solid var(--line);
      border-radius: 10px;
      padding: 12px;
      min-height: 155px;
      display: grid;
      gap: 10px;
      align-content: start;
    }
    .trend svg {
      width: 100%;
      height: 90px;
      border-radius: 6px;
      background: linear-gradient(180deg, #ecfeff, #ffffff);
    }
    .trend .points {
      font-size: 12px;
      color: var(--muted);
      overflow-wrap: anywhere;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 14px;
    }
    th, td {
      padding: 10px 8px;
      border-bottom: 1px solid var(--line);
      text-align: left;
    }
    th { color: var(--muted); font-weight: 600; }
    @media (max-width: 700px) {
      .container { padding: 14px; }
      .panel { padding: 14px; }
    }
  </style>
</head>
<body>
  <main class="container">
    <section class="panel">
      <h1>Dashboard Shell</h1>
      <p class="muted">Information hierarchy: headline KPIs, trend charts, and a breakdown table.</p>
      <p class="muted" id="generated-at"></p>
    </section>

    <section class="panel assumptions">
      <h2>Assumptions</h2>
      <ul id="assumptions-list"></ul>
    </section>

    <section class="panel">
      <h2>Headline KPIs</h2>
      <div id="kpi-grid" class="kpi-grid"></div>
    </section>

    <section class="panel">
      <h2>Trends</h2>
      <div id="trend-grid" class="trend-grid"></div>
    </section>

    <section class="panel">
      <h2>Breakdown Table</h2>
      <table>
        <thead>
          <tr>
            <th>Entity</th>
            <th>Value</th>
            <th>Share</th>
            <th>Notes</th>
          </tr>
        </thead>
        <tbody id="breakdown-body"></tbody>
      </table>
    </section>
  </main>

  <script>
    function makeSparkline(points) {
      if (!points.length) return "";
      const width = 300;
      const height = 90;
      const min = Math.min(...points);
      const max = Math.max(...points);
      const span = max - min || 1;
      const step = width / (points.length - 1 || 1);
      const coords = points.map((value, idx) => {
        const x = idx * step;
        const y = height - ((value - min) / span) * (height - 8) - 4;
        return x.toFixed(1) + "," + y.toFixed(1);
      }).join(" ");
      return "<svg viewBox='0 0 " + width + " " + height + "' preserveAspectRatio='none'>" +
        "<polyline fill='none' stroke='#0f766e' stroke-width='3' points='" + coords + "' />" +
        "</svg>";
    }

    async function loadDashboard() {
      const response = await fetch("/api/dashboard");
      const data = await response.json();

      document.getElementById("generated-at").textContent = "Generated: " + data.generatedAt;

      const assumptions = document.getElementById("assumptions-list");
      assumptions.innerHTML = data.assumptions.map(function(item) {
        return "<li>" + item + "</li>";
      }).join("");

      const kpiGrid = document.getElementById("kpi-grid");
      kpiGrid.innerHTML = data.kpis.map(function(kpi) {
        return "<article class='kpi'>" +
          "<div class='name'>" + kpi.name + "</div>" +
          "<div class='value'>" + kpi.value + "</div>" +
          "<div class='meta'>Delta: " + kpi.delta + " | Status: " + kpi.status + "</div>" +
          "</article>";
      }).join("");

      const trendGrid = document.getElementById("trend-grid");
      trendGrid.innerHTML = data.trends.map(function(trend) {
        return "<article class='trend'>" +
          "<strong>" + trend.name + "</strong>" +
          makeSparkline(trend.points || []) +
          "<div class='points'>Points: " + (trend.points || []).join(", ") + "</div>" +
          "</article>";
      }).join("");

      const breakdownBody = document.getElementById("breakdown-body");
      breakdownBody.innerHTML = data.breakdown.map(function(row) {
        return "<tr>" +
          "<td>" + row.entity + "</td>" +
          "<td>" + row.value + "</td>" +
          "<td>" + row.share + "</td>" +
          "<td>" + row.notes + "</td>" +
          "</tr>";
      }).join("");
    }

    loadDashboard().catch(function(err) {
      document.body.insertAdjacentHTML("beforeend", "<pre style='color:#b91c1c;padding:12px'>Failed to load dashboard data: " + err + "</pre>");
    });
  </script>
</body>
</html>
`
