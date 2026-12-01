package service

import (
	"math"
	"sort"
	"strconv"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 居民接受层是《共证》资格门的另一半（ADR-0023 解耦）：部门渗透成熟只证明
// 结构上的桥搭好了，结局还要求居民真正接受事实。此前这层只在结算时读取，
// 玩家看不到自己离 60% 还有多远，于是「分享给所有部门」这条最自然的玩法
// 会在居民层恒为 0 的情况下被其它结局收走。
//
// 事实进入居民层有两条路径（engine.ApplyPermeation）：部门成熟后向本部门
// 居民下沉（目标约为部门 B 的 0.9），以及公开发布后向全体居民扩散。
// 本文件只做只读派生：与 residentsAcceptFacts 用同一组常量、同一批事实
// （非泄漏/非派系），不写入任何状态、不消耗 RNG。month-left 投影直接把
// engine.ApplyPermeation 跑在居民与部门副本上，保证展示口径与真实月度结算
// 一致，不在这里复算一份 rate/cap。

// residentAcceptanceProjectionMonths 投影上限。部门→居民与发布→居民两条
// 边都在此窗口内收敛；留出较大余量只用于判断「按当前事实浓度是否永远
// 达不到」；不改变任何结算。
const residentAcceptanceProjectionMonths = 60

// buildResidentAcceptance 生成居民接受层快照。
func buildResidentAcceptance(station *model.Silo, cfg engine.InformationConfig) model.ResidentAcceptanceProgress {
	out := model.ResidentAcceptanceProgress{
		RequiredShare: informationResidentAcceptShare,
		RequiredFacts: informationGateFactCount,
	}
	if station == nil {
		out.MissingFacts = out.RequiredFacts
		return out
	}

	total := 0
	for i := range station.Residents {
		if residentCountsForAcceptance(&station.Residents[i]) {
			total++
		}
	}
	out.TotalResidents = total

	// 候选事实 = 已发布登记 ∪ 居民已持有 ∪ 部门已成熟（部门→居民边的入口）。
	// 泄漏/派系事实与结算口径同样排除。
	seen := map[string]bool{}
	facts := make([]string, 0, len(station.PublicEvidence))
	addFact := func(id string) {
		if id == "" || seen[id] || engine.IsLeakFact(id) || engine.IsFactionFact(id) {
			return
		}
		seen[id] = true
		facts = append(facts, id)
	}
	published := map[string]bool{}
	for _, rec := range station.PublicEvidence {
		published[rec.FactID] = true
		addFact(rec.FactID)
	}
	for i := range station.Residents {
		for _, belief := range station.Residents[i].Beliefs {
			addFact(belief.FactID)
		}
	}
	for i := range station.Professions {
		for _, belief := range station.Professions[i].Beliefs {
			if belief.Matured {
				addFact(belief.FactID)
			}
		}
	}
	sort.Strings(facts)

	if total == 0 {
		out.MissingFacts = out.RequiredFacts
		return out
	}

	projected := projectResidentAcceptance(station, cfg, facts, total, residentAcceptanceProjectionMonths)
	for _, factID := range facts {
		row := model.ResidentFactAcceptance{
			FactID:        factID,
			Published:     published[factID],
			Total:         total,
			RequiredCount: requiredAcceptCount(out.RequiredShare, total),
		}
		for i := range station.Residents {
			resident := &station.Residents[i]
			if !residentCountsForAcceptance(resident) {
				continue
			}
			belief := engine.BeliefIn(&resident.Beliefs, factID)
			if belief == nil {
				continue
			}
			row.Holders++
			if belief.B >= informationResidentAcceptB {
				row.Accepted++
			}
		}
		row.Share = float64(row.Accepted) / float64(total)
		row.Qualifies = row.Share >= out.RequiredShare
		row.Unheard = total - row.Holders
		// 已达标 = 0 个月；否则用真实渗透机制投影。投影不到 = -1，
		// 含义由前端区分「未发布」与「人口结构上达不到」。
		if row.Qualifies {
			row.MonthsLeft = 0
		} else if months, ok := projected[factID]; ok {
			row.MonthsLeft = months
		} else {
			row.MonthsLeft = -1
		}
		// 刚好压线：再少一位接受者就掉出计数。这是「跌破阈值」的提前量。
		row.AtRisk = row.Qualifies && row.Accepted == row.RequiredCount
		if row.Qualifies {
			out.AcceptedFacts++
		}
		out.Facts = append(out.Facts, row)
	}

	// 已计入的排前面，其次按接受比例高→低，最后按 ID 保证确定性。
	sort.SliceStable(out.Facts, func(i, j int) bool {
		a, b := out.Facts[i], out.Facts[j]
		if a.Qualifies != b.Qualifies {
			return a.Qualifies
		}
		if a.Share != b.Share {
			return a.Share > b.Share
		}
		return a.FactID < b.FactID
	})

	out.MissingFacts = out.RequiredFacts - out.AcceptedFacts
	if out.MissingFacts < 0 {
		out.MissingFacts = 0
	}
	out.GateOpen = out.AcceptedFacts >= out.RequiredFacts
	out.Warning = residentAcceptanceWarning(out)
	return out
}

func residentCountsForAcceptance(resident *model.Resident) bool {
	return resident != nil && resident.Alive && resident.Influence > 0
}

// requiredAcceptCount 与 residentsAcceptFacts 的 float 比较同口径：
// accepted/total >= share 等价于 accepted >= ceil(share*total)。
func requiredAcceptCount(share float64, total int) int {
	if total <= 0 {
		return 0
	}
	return int(math.Ceil(share*float64(total) - 1e-9))
}

// projectResidentAcceptance 把真实月度渗透跑在居民副本上，返回每份事实
// 首次达到门槛所需的月数。只复制居民与公开登记簿，不触碰真实状态。
func projectResidentAcceptance(station *model.Silo, cfg engine.InformationConfig, facts []string, total, maxMonths int) map[string]int {
	out := map[string]int{}
	if len(facts) == 0 || total <= 0 || maxMonths <= 0 {
		return out
	}
	probe := &model.Silo{
		PublicEvidence: append([]model.PublicEvidenceRecord(nil), station.PublicEvidence...),
		Residents:      make([]model.Resident, len(station.Residents)),
		Professions:    make([]model.Profession, len(station.Professions)),
	}
	for i := range station.Residents {
		probe.Residents[i] = station.Residents[i]
		probe.Residents[i].Beliefs = append([]model.FactBelief(nil), station.Residents[i].Beliefs...)
	}
	// 部门→居民边读取 Matured 与部门 B，必须一并复制，否则投影会漏掉
	// 「部门成熟后本部门居民才开始接受」这条最常用的路径。
	for i := range station.Professions {
		probe.Professions[i] = station.Professions[i]
		probe.Professions[i].Beliefs = append([]model.FactBelief(nil), station.Professions[i].Beliefs...)
	}
	pending := len(facts)
	for month := 1; month <= maxMonths && pending > 0; month++ {
		engine.ApplyPermeation(probe, cfg)
		for _, factID := range facts {
			if _, done := out[factID]; done {
				continue
			}
			accepted := 0
			for i := range probe.Residents {
				resident := &probe.Residents[i]
				if !residentCountsForAcceptance(resident) {
					continue
				}
				if belief := engine.BeliefIn(&resident.Beliefs, factID); belief != nil && belief.B >= informationResidentAcceptB {
					accepted++
				}
			}
			if float64(accepted)/float64(total) >= informationResidentAcceptShare {
				out[factID] = month
				pending--
			}
		}
	}
	return out
}

// residentAcceptanceWarning 只报需要提前看见的风险，不做鼓励式文案。
func residentAcceptanceWarning(progress model.ResidentAcceptanceProgress) string {
	if progress.TotalResidents == 0 {
		return "驻地没有可统计的存活居民：居民接受层无法成立。"
	}
	for _, fact := range progress.Facts {
		if fact.AtRisk {
			return "「" + fact.FactID + "」刚好压线（接受 " + strconv.Itoa(fact.Accepted) + "/需 " + strconv.Itoa(fact.RequiredCount) +
				"）：损失一位接受者，或新增一位从未听到它的居民，这条事实就会掉出计数。"
		}
	}
	for _, fact := range progress.Facts {
		if fact.Published && fact.Unheard > 0 {
			return "有 " + strconv.Itoa(fact.Unheard) + " 位居民在发布「" + fact.FactID +
				"」之后才出现，从未听到它；居民比例会因此被稀释，必要时需要重新发布同一条事实。"
		}
	}
	return ""
}
