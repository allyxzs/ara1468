package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	d := demo()
	if d.Headline != "5 targets · 4 scopes" || len(d.Queue) != 5 || len(d.ChairCircle) != 5 {
		t.Fatalf("demo: %+v", d)
	}
	if d.Queue[0].BestTime != "20:30" {
		t.Fatalf("queue not time-ordered: %+v", d.Queue[0])
	}
}
func TestWarnings(t *testing.T) {
	s := demoSession()
	s.Targets = append(s.Targets, Target{Name: "Faint Galaxy", Magnitude: 13.5, Altitude: 10, BestTime: "23:00", Minutes: 10})
	r, err := planSession(s)
	if err != nil || len(r.Warnings) == 0 {
		t.Fatalf("expected warnings, got %+v %v", r, err)
	}
}
func TestValidation(t *testing.T) {
	if _, err := planSession(Session{}); err == nil {
		t.Fatal("empty session must fail")
	}
	s := demoSession()
	s.Scopes[0].ApertureMM = 5
	if _, err := planSession(s); err == nil {
		t.Fatal("bad aperture must fail")
	}
}
func TestGrafico(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "#a3e635") {
		t.Fatal("grafico not deterministic/palette")
	}
}
func TestTrilingual(t *testing.T) {
	for _, tok := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1468-lang"} {
		if !strings.Contains(paginaHTML, tok) {
			t.Fatalf("missing %s", tok)
		}
	}
	for _, k := range []string{"kicker", "title", "subtitle", "run", "privacy", "result", "how", "limits", "output"} {
		if strings.Count(paginaHTML, `"`+k+`":`) != 3 {
			t.Fatalf("i18n key %s not in 3 languages", k)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "assets/demo.gif") {
			t.Fatalf("readme %s", f)
		}
	}
}
func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara1468" || h["porta"] != float64(14680) {
		t.Fatalf("health %+v", h)
	}
	body, _ := json.Marshal(demoSession())
	resp, err = http.Post(srv.URL+"/api/plan", "application/json", strings.NewReader(string(body)))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("plan status %v %v", resp, err)
	}
}
