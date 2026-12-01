package service

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"silo40/internal/model"
)

// 议事指令服务端门槛 (L3 产品壳 3b 的 P1 请求)。
//
// 语义：每个自然月最多 3 条指令；同一部门每月只能接 1 条。
// 「指令」= 玩家发起的一次动作 (ExecuteAction / BeginAction)，不含推进月份。
// 目标部门取 AgentAction.TargetDept；无部门的动作 (维护/资源/驻地行动)
// 仍然占用一条指令，但不会锁部门。
//
// 兼容性：默认关闭。既有动作语义、测试与存档行为逐位不变；产品壳在开局
// 请求里置 EnforceDirectiveBudget=true，或进程设置 SILO40_DIRECTIVE_BUDGET=1
// 才会由服务端拒绝超额指令。门槛只做发放前的校验，不改变任何已执行动作
// 的结算逻辑。
const monthlyDirectiveLimit = 3

// directiveLedger 是本月指令账本 (内存态，不落档)。
type directiveLedger struct {
	monthKey    string
	count       int
	departments map[string]bool
}

// directiveBudgetEnvEnabled 读取进程级开关。空值/0/false = 关闭。
func directiveBudgetEnvEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SILO40_DIRECTIVE_BUDGET"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// resetDirectiveBudgetIfNeeded 在自然月变化时清空本月指令账本。
func (s *GameService) resetDirectiveBudgetIfNeeded() {
	key := s.currentDirectiveMonthKey()
	if key == "" || key == s.directive.monthKey {
		return
	}
	s.directive = directiveLedger{monthKey: key, departments: map[string]bool{}}
}

func (s *GameService) currentDirectiveMonthKey() string {
	if s.silo == nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", s.silo.CurrentYear, s.silo.CurrentMonth)
}

// checkDirectiveBudget 在动作发放前校验本月预算。只在门槛开启时生效。
func (s *GameService) checkDirectiveBudget(action model.AgentAction) error {
	if !s.directiveBudgetEnabled {
		return nil
	}
	s.resetDirectiveBudgetIfNeeded()
	if s.directive.count >= monthlyDirectiveLimit {
		return fmt.Errorf("本月指令已用尽（%d/%d）：每个自然月最多写入 %d 条指令，请先结束本月",
			s.directive.count, monthlyDirectiveLimit, monthlyDirectiveLimit)
	}
	if dept := directiveDepartment(action); dept != "" && s.directive.departments[dept] {
		return fmt.Errorf("本月已向%s写入过指令：同一部门每月只能接一件指令", dept)
	}
	return nil
}

// recordDirectiveUse 在动作确认执行后记一条指令。同一个动作只记一次。
func (s *GameService) recordDirectiveUse(action model.AgentAction) {
	if !s.directiveBudgetEnabled {
		return
	}
	s.resetDirectiveBudgetIfNeeded()
	if s.directive.departments == nil {
		s.directive.departments = map[string]bool{}
	}
	s.directive.count++
	if dept := directiveDepartment(action); dept != "" {
		s.directive.departments[dept] = true
	}
}

func directiveDepartment(action model.AgentAction) string {
	return strings.TrimSpace(action.TargetDept)
}

// directiveBudgetView 返回只读投影，供快照与议程共用。
func (s *GameService) directiveBudgetView() *model.DirectiveBudgetView {
	if s.silo == nil {
		return nil
	}
	s.resetDirectiveBudgetIfNeeded()
	view := &model.DirectiveBudgetView{
		Limit:    monthlyDirectiveLimit,
		Used:     s.directive.count,
		Enforced: s.directiveBudgetEnabled,
		MonthKey: s.directive.monthKey,
	}
	if view.Used > view.Limit {
		view.Used = view.Limit
	}
	view.Remaining = view.Limit - view.Used
	if view.Remaining < 0 {
		view.Remaining = 0
	}
	if len(s.directive.departments) > 0 {
		view.Departments = make([]string, 0, len(s.directive.departments))
		for dept := range s.directive.departments {
			view.Departments = append(view.Departments, dept)
		}
		sort.Strings(view.Departments)
	}
	return view
}

// initDirectiveBudget 由开局/读档路径调用：设置开关并清空账本。
func (s *GameService) initDirectiveBudget(enforce bool) {
	s.directiveBudgetEnabled = enforce || directiveBudgetEnvEnabled()
	s.directive = directiveLedger{}
}
