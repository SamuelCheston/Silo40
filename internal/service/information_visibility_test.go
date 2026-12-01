package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 反馈面：渗透中的事实必须带当前信念强度，玩家才能看见"它正在掉、要不要补讲"；
// 刚过地板、计数尚未起步的也要列出，否则维护动作不可发现。泄漏/派系事实
// 不计入证据门，也不该出现在这里。
func TestInformationProgressExposesBeliefForPermeatingFacts(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "info-visibility.db"))
	req := threeSiloArchetypeRequest(2420, engine.ArchetypeBedrock)
	req.Profession = "Mines"
	req.StartYear = 120
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatal(err)
	}
	cfg := engine.DefaultInformationConfig()
	dept := &svc.silo.Professions[0]
	dept.Beliefs = []model.FactBelief{
		{FactID: "Mayor_1", B: 0.42, PermeationCounter: 0},
		{FactID: "Mayor_2", B: 0.29, PermeationCounter: 4}, // 已跌破地板，不再渗透
		{FactID: "leak:Mayor", B: 0.80, PermeationCounter: 2},
		{FactID: "faction:Mayor", B: 0.80, PermeationCounter: 2},
		{FactID: "Mayor_3", B: 0.90, Matured: true},
	}
	progress := svc.informationProgress()
	if progress == nil {
		t.Fatal("nil information progress")
	}
	var coverage *model.DepartmentFactCoverage
	for i := range progress.Departments {
		if progress.Departments[i].Name == dept.Name {
			coverage = &progress.Departments[i]
			break
		}
	}
	if coverage == nil {
		t.Fatalf("department %s missing from progress", dept.Name)
	}
	if len(coverage.Permeating) != 1 {
		t.Fatalf("want only the above-floor immature fact, got %+v", coverage.Permeating)
	}
	entry := coverage.Permeating[0]
	if entry.FactID != "Mayor_1" || entry.MonthsLeft != cfg.PermeationMonths || entry.Belief < 0.41 || entry.Belief > 0.43 {
		t.Fatalf("permeating entry should expose belief and full window: %+v", entry)
	}
}
