package main

import "math"

// Fragment is one forest patch under watch. All values are field readings
// supplied by the user; nothing is fetched from the network.
type Fragment struct {
	Name             string  `json:"name"`
	AreaHa           float64 `json:"areaHa"`
	SoilMoisturePct  float64 `json:"soilMoisturePct"`
	DaysWithoutRain  float64 `json:"daysWithoutRain"`
	TempC            float64 `json:"tempC"`
	WindKmh          float64 `json:"windKmh"`
	HeatSpots        float64 `json:"heatSpots"`
	CanopyPct        float64 `json:"canopyPct"`
	PestPct          float64 `json:"pestPct"`
	DeforestPressure float64 `json:"deforestPressure"` // 0-100, roads/edges/encroachment
}

type Risks struct {
	Fire         float64 `json:"fire"`
	Drought      float64 `json:"drought"`
	Pests        float64 `json:"pests"`
	Deforestation float64 `json:"deforestation"`
}

type Assessment struct {
	Name    string   `json:"name"`
	AreaHa  float64  `json:"areaHa"`
	Risks   Risks    `json:"risks"`
	Overall float64  `json:"overall"`
	Level   string   `json:"level"` // green | amber | red
	Plan    []string `json:"plan"`  // action codes, translated by the UI
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return math.Round(v*10) / 10
}

func Level(score float64) string {
	switch {
	case score >= 70:
		return "red"
	case score >= 40:
		return "amber"
	default:
		return "green"
	}
}

// Assess scores the four forest risks of one fragment (0-100 each) from
// simple, auditable field formulas — no black box.
func Assess(f Fragment) Assessment {
	dry := 100 - f.SoilMoisturePct
	fire := clamp(dry*0.30 + math.Min(f.DaysWithoutRain, 60)/60*30 +
		math.Max(0, f.TempC-25)*1.2 + f.WindKmh*0.5 + f.HeatSpots*6)
	drought := clamp(dry*0.50 + math.Min(f.DaysWithoutRain, 90)/90*40 +
		math.Max(0, f.TempC-28)*1.0)
	pests := clamp(f.PestPct*1.4 + (100-f.CanopyPct)*0.2 + math.Max(0, f.TempC-24)*0.8)
	deforest := clamp(f.DeforestPressure*0.8 + (100-f.CanopyPct)*0.3 + f.HeatSpots*3)
	overall := clamp(0.35*fire + 0.20*drought + 0.20*pests + 0.25*deforest)

	plan := []string{}
	if fire >= 70 {
		plan = append(plan, "firebreaks", "patrol24h", "noBurning")
	} else if fire >= 40 {
		plan = append(plan, "firebreaks", "patrolDaily")
	}
	if drought >= 40 {
		plan = append(plan, "mulch", "waterPoints")
	}
	if pests >= 40 {
		plan = append(plan, "trapMonitoring", "removeInfested")
	}
	if deforest >= 40 {
		plan = append(plan, "edgePatrol", "fenceSignage")
	}
	if len(plan) == 0 {
		plan = append(plan, "routineMonitoring")
	}
	return Assessment{Name: f.Name, AreaHa: f.AreaHa,
		Risks: Risks{Fire: fire, Drought: drought, Pests: pests, Deforestation: deforest},
		Overall: overall, Level: Level(overall), Plan: plan}
}

func AssessAll(fs []Fragment) []Assessment {
	out := make([]Assessment, len(fs))
	for i, f := range fs {
		out[i] = Assess(f)
	}
	return out
}

var PlanTextEN = map[string]string{
	"firebreaks":        "Open/maintain firebreaks around the fragment",
	"patrol24h":         "Round-the-clock fire patrol while risk stays red",
	"noBurning":         "Suspend any controlled burning nearby",
	"patrolDaily":       "Daily patrol at the hottest hours",
	"mulch":             "Mulch seedlings and exposed soil to hold moisture",
	"waterPoints":       "Check water points for wildlife and firefighting",
	"trapMonitoring":    "Install/inspect pest traps weekly",
	"removeInfested":    "Remove heavily infested trees under technical guidance",
	"edgePatrol":        "Patrol edges and access roads for encroachment",
	"fenceSignage":      "Repair fences and boundary signage",
	"routineMonitoring": "Routine monthly monitoring",
}
