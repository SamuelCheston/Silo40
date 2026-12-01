package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestResidentAcceptanceProgressVisible 锁定居民接受层的可见口径：
// 分母、接受比例、缺口人数、还缺几条、渗透剩余月，且投影必须与真实
// 月度渗透同口径（约 11 个月从 0.6 越过 0.75）。
func TestResidentAcceptanceProgressVisible(t *testing.T) {
	cfg := engine.DefaultInformationConfig()
	station := &model.Silo{}
	for i := 0; i < 5; i++ {
		station.Residents = append(station.Residents, model.Resident{ID: uint(i + 1), Alive: true, Influence: 0.5})
	}

	fresh := buildResidentAcceptance(station, cfg)
	if fresh.TotalResidents != 5 {
		t.Fatalf("resident denominator = %d, want 5", fresh.TotalResidents)
	}
	if fresh.AcceptedFacts != 0 || fresh.MissingFacts != informationGateFactCount || fresh.GateOpen {
		t.Fatalf("fresh resident layer should be empty: %+v", fresh)
	}
	if len(fresh.Facts) != 0 {
		t.Fatalf("fresh resident layer should list no facts: %+v", fresh.Facts)
	}

	// 发布两份核心事实：居民在发布时被播下 0.6，但还没有人越过 0.75。
	for _, factID := range []string{"Judicial_1", "Judicial_2"} {
		station.PublicEvidence = append(station.PublicEvidence,
			model.PublicEvidenceRecord{FactID: factID, Provenance: 1.0, Coverage: 0.9})
		for i := range station.Residents {
			station.Residents[i].Beliefs = append(station.Residents[i].Beliefs,
				model.FactBelief{FactID: factID, B: 0.6})
		}
	}
	seeded := buildResidentAcceptance(station, cfg)
	if seeded.AcceptedFacts != 0 || seeded.GateOpen {
		t.Fatalf("residents should not accept at the 0.6 seed: %+v", seeded)
	}
	if len(seeded.Facts) != 2 {
		t.Fatalf("expected the two published facts, got %+v", seeded.Facts)
	}
	for _, fact := range seeded.Facts {
		if !fact.Published || fact.Holders != 5 || fact.Accepted != 0 {
			t.Fatalf("fact %s not fully seeded: %+v", fact.FactID, fact)
		}
		if fact.MonthsLeft != 11 {
			t.Fatalf("projected months to accept for %s = %d, want 11 (0.6→0.75 at 0.12/month)",
				fact.FactID, fact.MonthsLeft)
		}
		if fact.Qualifies || fact.AtRisk {
			t.Fatalf("fact %s should not qualify before permeation: %+v", fact.FactID, fact)
		}
	}

	// 真实月度渗透 11 次后，两条事实都应有 ≥60% 居民达到 0.75。
	for month := 0; month < 11; month++ {
		engine.ApplyPermeation(station, cfg)
	}
	done := buildResidentAcceptance(station, cfg)
	if !done.GateOpen || done.AcceptedFacts < informationGateFactCount {
		t.Fatalf("resident gate did not open after 11 real months: %+v", done)
	}
	if done.MissingFacts != 0 {
		t.Fatalf("missing facts = %d, want 0", done.MissingFacts)
	}
	for _, fact := range done.Facts {
		if !fact.Qualifies || fact.MonthsLeft != 0 {
			t.Fatalf("fact %s not counted after permeation: %+v", fact.FactID, fact)
		}
	}
}

// TestResidentAcceptanceShowsDepartmentToResidentPath 锁定部门→居民边在
// 可见层是可预期的：部门事实成熟后，本部门居民从 0 开始接受，面板必须
// 给出「还需几个月」而不是一直显示 0。
func TestResidentAcceptanceShowsDepartmentToResidentPath(t *testing.T) {
	cfg := engine.DefaultInformationConfig()
	station := &model.Silo{
		Professions: []model.Profession{{
			ID: 1, Name: "IT",
			Beliefs: []model.FactBelief{{FactID: "Judicial_1", B: 0.90, Matured: true}},
		}},
	}
	for i := 0; i < 5; i++ {
		station.Residents = append(station.Residents, model.Resident{
			ID: uint(i + 1), ProfessionID: 1, Profession: "IT", Alive: true, Influence: 0.5,
		})
	}

	progress := buildResidentAcceptance(station, cfg)
	if len(progress.Facts) != 1 {
		t.Fatalf("matured department fact not surfaced to the resident layer: %+v", progress.Facts)
	}
	fact := progress.Facts[0]
	if fact.Published {
		t.Fatalf("fixture fact should not be published: %+v", fact)
	}
	if fact.Holders != 0 || fact.Accepted != 0 {
		t.Fatalf("residents should start unheard before the edge runs: %+v", fact)
	}
	// 部门 B=0.90 → 目标 0.81 截到 0.80；从 0 收敛到 0.75 约需 22 个月。
	if fact.MonthsLeft <= 0 {
		t.Fatalf("department→resident path should project a countdown, got %+v", fact)
	}
}

// TestResidentAcceptanceWarnsBeforeDrop 锁定「跌破阈值要提前可见」：
// 刚好压线的事实必须标记 AtRisk 并给出后果说明，而不是静默归零。
func TestResidentAcceptanceWarnsBeforeDrop(t *testing.T) {
	cfg := engine.DefaultInformationConfig()
	station := &model.Silo{}
	for i := 0; i < 5; i++ {
		station.Residents = append(station.Residents, model.Resident{ID: uint(i + 1), Alive: true, Influence: 0.5})
	}
	station.PublicEvidence = append(station.PublicEvidence,
		model.PublicEvidenceRecord{FactID: "Judicial_1", Provenance: 1.0, Coverage: 0.9})
	// 3/5 = 60% 刚好压线；2 人从未听到该事实。
	for i := range station.Residents {
		belief := 0.10
		if i < 3 {
			belief = informationResidentAcceptB + 0.02
		}
		station.Residents[i].Beliefs = []model.FactBelief{{FactID: "Judicial_1", B: belief}}
	}

	progress := buildResidentAcceptance(station, cfg)
	var row *model.ResidentFactAcceptance
	for i := range progress.Facts {
		if progress.Facts[i].FactID == "Judicial_1" {
			row = &progress.Facts[i]
		}
	}
	if row == nil || !row.Qualifies || !row.AtRisk {
		t.Fatalf("exactly-threshold fact not flagged at risk: %+v", row)
	}
	if progress.Warning == "" {
		t.Fatal("drop risk was not surfaced before the threshold was lost")
	}
}

// TestInformationProgressExposesResidentLayer 锁定接线：每次状态快照都带
// 居民接受层，玩家不必读内部状态才知道居民层是否吃饱。
func TestInformationProgressExposesResidentLayer(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "resident-layer.db"))
	req := threeSiloRequest(2402)
	req.Profession = "IT"
	state, err := svc.CreateGame(req)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	if state.InformationProgress == nil {
		t.Fatal("state lacks information_progress")
	}
	resident := state.InformationProgress.Resident
	if resident.RequiredShare != informationResidentAcceptShare || resident.RequiredFacts != informationGateFactCount {
		t.Fatalf("resident gate constants not exposed: %+v", resident)
	}
	if resident.TotalResidents <= 0 {
		t.Fatalf("resident denominator is not visible: %+v", resident)
	}
	if resident.AcceptedFacts != 0 || resident.MissingFacts != informationGateFactCount || resident.GateOpen {
		t.Fatalf("fresh resident layer should be unmet: %+v", resident)
	}
}
