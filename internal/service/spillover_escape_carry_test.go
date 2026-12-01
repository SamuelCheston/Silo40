package service

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"silo40/internal/model"
)

// spilloverCarryFixture 出发结算夹具：与 TestEscapeDepartureSettlement 同口径，
// 只补上外溢准备账本 (实体交接信道 + 包裹)。
func spilloverCarryFixture(t *testing.T) (*GameService, *model.Silo) {
	t.Helper()
	svc, station, _ := weightedEndingFixture("REBELLION")
	station.TotalPopulation = 10000
	station.Rebellion = 0.8
	station.TopStance = model.TopStanceState{
		Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceNonBlock,
	}
	station.EscapePrep = model.EscapePreparation{
		Initialized:      true,
		SuitsFunctional:  200,
		SuppliesPacked:   500,
		MaterialsPacked:  80,
		PlanCompleteness: 4.0 / 6.0,
		PlanRoles:        []string{"agricultural", "mechanical", "medical", "supply"},
		DrillLevel:       0.6,
		CareReady:        0.5,
		ProductionStart:  true,
		ReceptionStage:   model.ReceptionConfirmed,
	}
	station.SpilloverPrep = model.SpilloverPreparation{
		PackageQuality: 0.80,
		Channels: []model.SpilloverChannel{{
			Kind: model.SpilloverChannelPhysicalHandoff, TargetSilo: 1,
			Reliability: 0.5, Year: 122, Month: 1,
		}},
	}
	return svc, station
}

// TestEscapeGroupCarriesSpilloverPackage G7：实体交接与逃出群体的顺带携带落在
// 出发结算，不在投递侧。
//
//   - 有人出发且已有实体交接信道与包裹 → 包裹随群体带走：写 CarriedPackage、
//     记一条已送达的实体交接账、信道使用 +1、组织侧暴露 +一次；
//   - 不追加 World.OutboundSignals (逃出者带走的材料首先归《越岭》幸存事实，
//     计入外溢须显式再传递，不能自动双算)；
//   - 零值安全：无包裹或无实体信道时，出发结算的账本与状态逐位不变；
//   - 同状态双跑结果完全一致 (不消耗随机源)。
func TestEscapeGroupCarriesSpilloverPackage(t *testing.T) {
	const carrySuspicion = 0.03 // spilloverUseSuspicionPhysical

	t.Run("carries package and records exposure", func(t *testing.T) {
		svc, station := spilloverCarryFixture(t)
		beforeSignals := 0
		if svc.world != nil {
			beforeSignals = len(svc.world.OutboundSignals)
		}
		beforeSuspicion := station.EscapeResponse.OrgSuspicion
		settle := svc.settleEscapeDeparture(station, nil)
		if settle == nil || settle.Departed <= 0 {
			t.Fatalf("fixture must depart: %+v", settle)
		}
		wantCarried := 0.80 * spilloverTransitSurvivalPhysical
		if math.Abs(station.EscapedGroup.CarriedPackage-wantCarried) > 1e-9 {
			t.Fatalf("carried package = %v, want %v", station.EscapedGroup.CarriedPackage, wantCarried)
		}
		if station.SpilloverPrep.PackageQuality != 0 {
			t.Fatalf("package must leave the silo with the group, still %.3f", station.SpilloverPrep.PackageQuality)
		}
		if got := len(station.SpilloverPrep.Deliveries); got != 1 {
			t.Fatalf("one physical handoff record expected, got %d", got)
		}
		record := station.SpilloverPrep.Deliveries[0]
		if record.Kind != model.SpilloverChannelPhysicalHandoff || !record.Delivered {
			t.Fatalf("delivery record must be a delivered physical handoff: %+v", record)
		}
		if math.Abs(record.Quality-wantCarried) > 1e-9 {
			t.Fatalf("record quality = %v, want %v", record.Quality, wantCarried)
		}
		if station.SpilloverPrep.Channels[0].Uses != 1 {
			t.Fatalf("physical channel use = %d, want 1", station.SpilloverPrep.Channels[0].Uses)
		}
		if got, want := station.EscapeResponse.OrgSuspicion, beforeSuspicion+carrySuspicion; math.Abs(got-want) > 1e-9 {
			t.Fatalf("org suspicion = %v, want %v", got, want)
		}
		if svc.world != nil && len(svc.world.OutboundSignals) != beforeSignals {
			t.Fatalf("carried package must not enter OutboundSignals: %d → %d",
				beforeSignals, len(svc.world.OutboundSignals))
		}
		found := false
		for _, note := range settle.Notes {
			if strings.Contains(note, "实体交接") {
				found = true
			}
		}
		if !found {
			t.Fatalf("settlement notes must record the carried package: %v", settle.Notes)
		}
	})

	t.Run("zero value stays unchanged", func(t *testing.T) {
		svc, station := spilloverCarryFixture(t)
		station.SpilloverPrep = model.SpilloverPreparation{}
		settle := svc.settleEscapeDeparture(station, nil)
		if settle == nil || settle.Departed <= 0 {
			t.Fatalf("fixture must depart: %+v", settle)
		}
		if station.EscapedGroup.CarriedPackage != 0 {
			t.Fatalf("no package means no carried package, got %v", station.EscapedGroup.CarriedPackage)
		}
		if len(station.SpilloverPrep.Deliveries) != 0 {
			t.Fatalf("no package means no delivery record, got %+v", station.SpilloverPrep.Deliveries)
		}
		if station.EscapeResponse.OrgSuspicion != 0 {
			t.Fatalf("no package means no physical exposure, got %v", station.EscapeResponse.OrgSuspicion)
		}
	})

	t.Run("json round trip and legacy zero value", func(t *testing.T) {
		svc, station := spilloverCarryFixture(t)
		svc.settleEscapeDeparture(station, nil)
		blob, err := json.Marshal(station.EscapedGroup)
		if err != nil {
			t.Fatalf("marshal escape group: %v", err)
		}
		var loaded model.EscapeGroup
		if err := json.Unmarshal(blob, &loaded); err != nil {
			t.Fatalf("unmarshal escape group: %v", err)
		}
		if loaded.CarriedPackage != station.EscapedGroup.CarriedPackage {
			t.Fatalf("carried package lost on round trip: %v -> %v",
				station.EscapedGroup.CarriedPackage, loaded.CarriedPackage)
		}
		// 旧档字段缺省 = 零值，不得因新增字段拒绝读档或改变语义。
		var legacy model.EscapeGroup
		if err := json.Unmarshal([]byte(`{"departed":5,"surviving":true}`), &legacy); err != nil {
			t.Fatalf("legacy payload rejected: %v", err)
		}
		if legacy.Departed != 5 || !legacy.Surviving || legacy.CarriedPackage != 0 {
			t.Fatalf("legacy payload semantics changed: %+v", legacy)
		}
	})

	t.Run("deterministic double run", func(t *testing.T) {
		type snapshot struct {
			carried    float64
			deliveries []model.SpilloverDelivery
			uses       int
			suspicion  float64
			signals    int
		}
		run := func() snapshot {
			svc, station := spilloverCarryFixture(t)
			svc.settleEscapeDeparture(station, nil)
			signals := 0
			if svc.world != nil {
				signals = len(svc.world.OutboundSignals)
			}
			return snapshot{
				carried:    station.EscapedGroup.CarriedPackage,
				deliveries: append([]model.SpilloverDelivery(nil), station.SpilloverPrep.Deliveries...),
				uses:       station.SpilloverPrep.Channels[0].Uses,
				suspicion:  station.EscapeResponse.OrgSuspicion,
				signals:    signals,
			}
		}
		a, b := run(), run()
		if a.carried != b.carried || a.uses != b.uses || a.suspicion != b.suspicion || a.signals != b.signals ||
			len(a.deliveries) != len(b.deliveries) {
			t.Fatalf("same-state double run diverged: %+v vs %+v", a, b)
		}
		for i := range a.deliveries {
			if a.deliveries[i] != b.deliveries[i] {
				t.Fatalf("delivery %d diverged: %+v vs %+v", i, a.deliveries[i], b.deliveries[i])
			}
		}
	})
}
