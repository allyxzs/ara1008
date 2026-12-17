package main

// DemoFragments are fixed fictional readings (reference date 2026-12-17),
// so the demo is deterministic and fully offline.
func DemoFragments() []Fragment {
	return []Fragment{
		{Name: "Serra Alta", AreaHa: 420, SoilMoisturePct: 18, DaysWithoutRain: 46, TempC: 34, WindKmh: 22, HeatSpots: 3, CanopyPct: 71, PestPct: 12, DeforestPressure: 55},
		{Name: "Vale do Rio Claro", AreaHa: 260, SoilMoisturePct: 44, DaysWithoutRain: 12, TempC: 29, WindKmh: 10, HeatSpots: 0, CanopyPct: 88, PestPct: 6, DeforestPressure: 20},
		{Name: "Borda da Estrada", AreaHa: 95, SoilMoisturePct: 26, DaysWithoutRain: 30, TempC: 32, WindKmh: 16, HeatSpots: 1, CanopyPct: 54, PestPct: 28, DeforestPressure: 82},
		{Name: "Reserva Neblina", AreaHa: 610, SoilMoisturePct: 63, DaysWithoutRain: 4, TempC: 24, WindKmh: 6, HeatSpots: 0, CanopyPct: 94, PestPct: 3, DeforestPressure: 8},
	}
}
