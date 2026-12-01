package service

// Parity harness: plays deterministic seeded three-silo games through the full
// service stack (real content, real DB, save/resume round-trip, scripted actions)
// and dumps records as JSON. The v8 baseline (references/parity-v8-three-silo.json)
// replaces the invalidated v6/v7 records; later refactors must diff against it.
//
// Opt-in via SILO40_PARITY_DUMP=<output.json> (dump only) or
// SILO40_PARITY_COMPARE=1 (assert the live run matches the committed baseline);
// both skip otherwise. The compare mode is what CI runs: any drift is a hard
// failure that names the seed, field, expected and actual value.

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"silo40/internal/model"
	"silo40/internal/repository"
)

// paritySeeds 是 v8 基线的固定种子集（与 commit b4e8fcf 重建时一致）。
func paritySeeds() []int64 { return []int64{7, 8, 9, 10, 11, 12} }

// parityBaselinePath 相对测试工作目录（internal/service）指向仓库内基线。
const parityBaselinePath = "../../references/parity-v8-three-silo.json"

type parityRecord struct {
	Seed          int64    `json:"seed"`
	Station       string   `json:"station"`
	SiloIDs       []uint   `json:"silo_ids"`
	SiloNames     []string `json:"silo_names"`
	Ending        string   `json:"ending"`
	Won           bool     `json:"won"`
	Months        int      `json:"months"`
	Year          int      `json:"year"`
	Month         int      `json:"month"`
	Population    int      `json:"population"`
	Rebellion     float64  `json:"rebellion"`
	Cohesion      float64  `json:"cohesion"`
	Legitimacy    float64  `json:"legitimacy"`
	HistoryBurden float64  `json:"history_burden"`
	SafeguardRisk float64  `json:"safeguard_risk"`
	AgentAP       float64  `json:"agent_ap"`
	Suspicion     float64  `json:"suspicion"`
	Fragments     int      `json:"fragments"`
	// 20 分册 §7.1：新增反制账本必须进快照，双跑契约覆盖 T1-3/T2-4/
	// T3-1b/T3-2 的窗口计数与一次性去重标记。
	Countermeasure model.CountermeasureState `json:"countermeasure"`
	Fires          map[string]int            `json:"fires"`
	Resources      map[string]int64          `json:"resources"`
}

// newParityService builds a service bound to a fixed DB path (so Resume can
// be tested against the same file) with the repository's real content.
func newParityService(t *testing.T, dbPath string) *GameService {
	t.Helper()
	db, err := repository.InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	svc := NewGameService(db)
	dirs, err := resolveContentDirectories()
	if err != nil {
		t.Fatalf("resolve content directories: %v", err)
	}
	if err := svc.syncContentDefinitions(dirs); err != nil {
		t.Fatalf("sync content definitions: %v", err)
	}
	if err := svc.loadContentDefinitions(); err != nil {
		t.Fatalf("load content definitions: %v", err)
	}
	return svc
}

func runParityRecords(t *testing.T) []parityRecord {
	t.Helper()
	seeds := paritySeeds()
	records := make([]parityRecord, 0, len(seeds))
	for _, seed := range seeds {
		records = append(records, runParityGame(t, seed))
	}
	return records
}

func TestParityHarnessDump(t *testing.T) {
	outPath := os.Getenv("SILO40_PARITY_DUMP")
	if outPath == "" {
		t.Skip("set SILO40_PARITY_DUMP=<file> to dump parity records")
	}
	records := runParityRecords(t)
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		t.Fatalf("marshal records: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatalf("write dump: %v", err)
	}
	t.Logf("parity records written to %s", outPath)
}

// TestParityHarnessCompare 用同一 harness 重跑固定种子并与仓库内 v8 基线逐字段
// 比对。任何差异都判红并打印 seed / 字段 / 期望 / 实际；它证明的是「服务路径
// 轨迹确定性」，不是结局分布或平衡结论。
func TestParityHarnessCompare(t *testing.T) {
	if os.Getenv("SILO40_PARITY_COMPARE") == "" {
		t.Skip("set SILO40_PARITY_COMPARE=1 to compare against references/parity-v8-three-silo.json")
	}
	baseline, err := os.ReadFile(parityBaselinePath)
	if err != nil {
		t.Fatalf("read parity baseline %s: %v", parityBaselinePath, err)
	}
	var want []parityRecord
	if err := json.Unmarshal(baseline, &want); err != nil {
		t.Fatalf("parse parity baseline %s: %v", parityBaselinePath, err)
	}
	got := runParityRecords(t)
	if len(got) != len(want) {
		t.Fatalf("parity record count = %d, baseline has %d", len(got), len(want))
	}
	for i := range want {
		if reflect.DeepEqual(got[i], want[i]) {
			continue
		}
		t.Fatalf("parity baseline mismatch at record %d (seed %d):\n%s",
			i, want[i].Seed, parityRecordDiff(want[i], got[i]))
	}
	t.Logf("parity baseline matched: %d records (%s)", len(got), parityBaselinePath)
}

// parityRecordDiff 把两条记录展开成 JSON 对象，逐顶层字段列出差异，便于定位。
func parityRecordDiff(want, got parityRecord) string {
	wrap := func(rec parityRecord) map[string]any {
		raw, err := json.Marshal(rec)
		if err != nil {
			return map[string]any{"marshal_error": err.Error()}
		}
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil {
			return map[string]any{"unmarshal_error": err.Error()}
		}
		return obj
	}
	wantObj, gotObj := wrap(want), wrap(got)
	keys := make([]string, 0, len(wantObj)+len(gotObj))
	seen := map[string]bool{}
	for key := range wantObj {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	for key := range gotObj {
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var lines []string
	for _, key := range keys {
		wv, gv := wantObj[key], gotObj[key]
		if reflect.DeepEqual(wv, gv) {
			continue
		}
		lines = append(lines, fmt.Sprintf("  field %s: want %v, got %v", key, wv, gv))
	}
	if len(lines) == 0 {
		return "  records differ in nested value with no top-level field divergence"
	}
	return strings.Join(lines, "\n")
}

func runParityGame(t *testing.T, seed int64) parityRecord {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "parity.db")
	svc := newParityService(t, dbPath)

	req := threeSiloRequest(seed)
	req.AgentName = "ParityAgent"
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game seed %d: %v", seed, err)
	}

	// Independent policy RNG: must never consume the game's stream.
	policy := rand.New(rand.NewSource(seed ^ 0x5110))

	months := 0
	for m := 1; m <= 200; m++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("seed %d pass time month %d: %v", seed, m, err)
		}
		months = m

		// Scripted deterministic actions. The server refuses actions once the
		// game has ended (P0-4), so skip the scripted moves past the ending.
		if !svc.gameOver() && m%7 == 0 && svc.agent.ActionPoints >= 10 {
			if _, err := svc.ExecuteAction(model.AgentAction{
				Type: model.ActionGatherInfo, TargetDept: "Mayor", Cost: 0,
			}); err != nil {
				t.Fatalf("seed %d gather month %d: %v", seed, m, err)
			}
		}
		if !svc.gameOver() && m%23 == 0 && svc.agent.ActionPoints >= 15 && policy.Float64() < 0.8 {
			if _, err := svc.ExecuteAction(model.AgentAction{
				Type: model.ActionBuildConnection, TargetDept: "Mines", Cost: 0,
			}); err != nil {
				t.Fatalf("seed %d build month %d: %v", seed, m, err)
			}
		}

		// Mid-game save/load round-trip: persist, then resume in a fresh
		// service bound to the same DB.
		if m == 100 {
			if err := svc.persist(); err != nil {
				t.Fatalf("seed %d persist: %v", seed, err)
			}
			fresh := newParityService(t, dbPath)
			if err := fresh.Resume(); err != nil {
				t.Fatalf("seed %d resume: %v", seed, err)
			}
			svc = fresh
		}

		if svc.gameOver() {
			break
		}
	}

	state, err := svc.GetState()
	if err != nil {
		t.Fatalf("seed %d get state: %v", seed, err)
	}
	silo := state.Silo

	rec := parityRecord{
		Seed:           seed,
		Station:        silo.Name,
		SiloIDs:        sortedSiloIDs(svc.silos),
		SiloNames:      make([]string, 0, len(svc.silos)),
		Months:         months,
		Year:           silo.CurrentYear,
		Month:          silo.CurrentMonth,
		Population:     silo.TotalPopulation,
		Rebellion:      silo.Rebellion,
		Cohesion:       silo.Cohesion,
		Legitimacy:     silo.Legitimacy,
		HistoryBurden:  silo.HistoryBurden,
		SafeguardRisk:  silo.SafeguardRisk,
		AgentAP:        state.Agent.ActionPoints,
		Suspicion:      state.Agent.SuspicionLevel,
		Fragments:      len(state.Agent.KnownFragments),
		Countermeasure: silo.Countermeasure,
		Fires:          map[string]int{},
		Resources:      map[string]int64{},
	}
	if silo.VictoryStatus != nil {
		rec.Ending = silo.VictoryStatus.Type
		rec.Won = silo.VictoryStatus.IsWon

	} else {
		rec.Ending = "NO_ENDING(max_months)"
	}
	for _, worldSilo := range svc.silos {
		rec.SiloNames = append(rec.SiloNames, worldSilo.Name)
	}
	for _, entry := range svc.eventLogs {
		key := entry.EventID
		if entry.Category != "" {
			key = entry.Category + ":" + entry.EventID
		}
		rec.Fires[key]++
	}
	for _, res := range silo.Resources {
		rec.Resources[res.Type] = int64(res.Amount)
	}
	return rec
}
