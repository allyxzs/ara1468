package main

import (
	"fmt"
	"math"
	"sort"
)

type Member struct {
	Name string `json:"name"`
	Role string `json:"role"`
}
type Scope struct {
	Name       string `json:"name"`
	ApertureMM int    `json:"aperture_mm"`
	Owner      string `json:"owner"`
}
type Target struct {
	Name      string  `json:"name"`
	Magnitude float64 `json:"magnitude"`
	Altitude  float64 `json:"altitude_deg"`
	BestTime  string  `json:"best_time"`
	Minutes   int     `json:"minutes"`
}
type Session struct {
	Club    string   `json:"club"`
	Date    string   `json:"date"`
	Members []Member `json:"members"`
	Scopes  []Scope  `json:"scopes"`
	Targets []Target `json:"targets"`
}
type Assignment struct {
	Target   string `json:"target"`
	Scope    string `json:"scope"`
	Owner    string `json:"owner"`
	BestTime string `json:"best_time"`
	Minutes  int    `json:"minutes"`
	Note     string `json:"note"`
}
type Result struct {
	Headline    string       `json:"headline"`
	Score       int          `json:"score"`
	Club        string       `json:"club"`
	ChairCircle []string     `json:"chair_circle"`
	Queue       []Assignment `json:"queue"`
	Warnings    []string     `json:"warnings"`
	TotalMinutes int         `json:"total_minutes"`
	Note        string       `json:"note"`
}

// limiting magnitude for an aperture (approx): 2.1 + 5*log10(aperture_mm)
func limitingMag(apertureMM int) float64 {
	if apertureMM <= 0 {
		return 0
	}
	return 2.1 + 5*math.Log10(float64(apertureMM))
}

func planSession(s Session) (Result, error) {
	if len(s.Members) == 0 {
		return Result{}, fmt.Errorf("members required")
	}
	if len(s.Scopes) == 0 {
		return Result{}, fmt.Errorf("scopes required")
	}
	if len(s.Targets) == 0 {
		return Result{}, fmt.Errorf("targets required")
	}
	for _, sc := range s.Scopes {
		if sc.ApertureMM < 30 || sc.ApertureMM > 1000 {
			return Result{}, fmt.Errorf("scope %s aperture_mm must be 30..1000", sc.Name)
		}
	}
	targets := append([]Target(nil), s.Targets...)
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].BestTime != targets[j].BestTime {
			return targets[i].BestTime < targets[j].BestTime
		}
		return targets[i].Name < targets[j].Name
	})
	scopes := append([]Scope(nil), s.Scopes...)
	sort.Slice(scopes, func(i, j int) bool { return scopes[i].ApertureMM > scopes[j].ApertureMM })
	res := Result{Club: s.Club, Note: "Planning aid — check weather, site rules and red-light etiquette before the session."}
	for _, m := range s.Members {
		res.ChairCircle = append(res.ChairCircle, m.Name)
	}
	for i, t := range targets {
		if t.Minutes <= 0 {
			t.Minutes = 15
		}
		// faintest targets get the biggest scope; rotate otherwise
		sc := scopes[i%len(scopes)]
		if t.Magnitude >= 9 {
			sc = scopes[0]
		}
		note := "ok"
		if t.Altitude < 20 {
			note = "low altitude — observe early or expect haze"
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s is low (%.0f°)", t.Name, t.Altitude))
		}
		if t.Magnitude > limitingMag(sc.ApertureMM) {
			note = "too faint for assigned scope"
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s mag %.1f exceeds %s limit %.1f", t.Name, t.Magnitude, sc.Name, limitingMag(sc.ApertureMM)))
		}
		res.Queue = append(res.Queue, Assignment{Target: t.Name, Scope: sc.Name, Owner: sc.Owner, BestTime: t.BestTime, Minutes: t.Minutes, Note: note})
		res.TotalMinutes += t.Minutes
	}
	if res.Warnings == nil {
		res.Warnings = []string{}
	}
	res.Score = len(res.Queue)
	res.Headline = fmt.Sprintf("%d targets · %d scopes", len(res.Queue), len(s.Scopes))
	return res, nil
}

func demoSession() Session {
	return Session{
		Club: "Backyard Astronomy Club", Date: "2026-12-18",
		Members: []Member{{"Ana", "host"}, {"Beto", "scope lead"}, {"Cida", "newcomer buddy"}, {"Davi", "photographer"}, {"Elisa", "snacks"}},
		Scopes: []Scope{
			{"Dobson 200", 200, "Beto"}, {"Refractor 90", 90, "Ana"},
			{"Newton 150", 150, "Davi"}, {"Binoculars 50", 50, "Cida"},
		},
		Targets: []Target{
			{"Jupiter", -2.2, 55, "20:30", 20}, {"M42 Orion Nebula", 4.0, 48, "21:15", 25},
			{"M31 Andromeda", 3.4, 62, "20:45", 20}, {"M13 Hercules Cluster", 5.8, 35, "22:00", 15},
			{"Double Cluster", 5.3, 70, "21:40", 15},
		},
	}
}
func demo() Result { r, _ := planSession(demoSession()); return r }
