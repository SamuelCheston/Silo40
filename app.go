package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"silo40/internal/api"
	"silo40/internal/cache"
	"silo40/internal/engine"
	"silo40/internal/llm"
	"silo40/internal/model"
	"silo40/internal/repository"
	"silo40/internal/service"

	"gorm.io/gorm"
)

// dbFileName 存档数据库文件名（工作目录下）。
const dbFileName = "silo40.db"

// 桌面玩家当前只能以普通居民部门开局。其余部门仍用于 NPC、剧情和本地
// 模拟验收；限制只作用于玩家创建入口，不删除底层职业与初始化逻辑。
var playerSelectableProfessions = []string{
	"Medical",
	"Supply",
	"Mechanical",
	"Agricultural",
}

func validatePlayerProfession(profession string) error {
	for _, allowed := range playerSelectableProfessions {
		if profession == allowed {
			return nil
		}
	}
	return fmt.Errorf("profession %q is not selectable by the player; choose one of: %s",
		profession, strings.Join(playerSelectableProfessions, ", "))
}

// App struct
type App struct {
	ctx          context.Context
	db           *gorm.DB
	gameService  *service.GameService
	debugHTTPAPI *api.DebugHTTPServer
	eventsFS     embed.FS
	ready        chan struct{}
}

// NewApp creates a new App application struct
func NewApp(events embed.FS) *App {
	return &App{
		eventsFS: events,
		ready:    make(chan struct{}),
	}
}

// startup is called when the app starts.
func (a *App) startup(ctx context.Context) {
	if a.ready != nil {
		defer close(a.ready)
	}
	a.ctx = ctx

	// Initialize Cache (100MB)
	cacheSize := 100 * 1024 * 1024
	cache.InitCache(cacheSize)
	log.Println("FreeCache initialized")

	// Initialize SQLite DB
	db, err := repository.InitDB(dbFileName)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	a.db = db

	// 无版本标记的旧档：启动时一次性显式升级到 v1（先做带时间戳备份，
	// 事务内补写标记并留痕）。失败则库保持原样、备份留存，直接终止启动。
	if _, err := service.UpgradeLegacySave(a.db, dbFileName); err != nil {
		log.Fatalf("legacy save upgrade failed: %v", err)
	}
	// v1 单堡档 → v2 世界模型：接力升级（同样的备份+事务+回读校验语义）。
	if _, err := service.UpgradeV1ToWorldSave(a.db, dbFileName); err != nil {
		log.Fatalf("v1 world upgrade failed: %v", err)
	}
	// v2 世界模型 → v3 双地堡：接力升级（同样的备份+事务+回读校验语义）。
	if _, err := service.UpgradeV2ToTwoSiloSave(a.db, dbFileName); err != nil {
		log.Fatalf("v2 two-silo upgrade failed: %v", err)
	}
	// v3 双地堡 → v4 派系持久身份：接力升级（同样的备份+事务+回读校验语义）。
	if _, err := service.UpgradeV3ToFactionIdentitySave(a.db, dbFileName); err != nil {
		log.Fatalf("v3 faction identity upgrade failed: %v", err)
	}
	// The legacy chain stops at v5. Resume then rejects that incompatible
	// identity model explicitly; upgrading fields never implies v6 compatibility.
	if _, err := service.UpgradeV4ToPlayableWorldSave(a.db, dbFileName); err != nil {
		log.Fatalf("v4 playable world upgrade failed: %v", err)
	}
	// v7 progression saves gain the independent authority state. v5/v6 remain
	// explicitly incompatible and therefore never enter this migration.
	// 整条 v7→v15 链仅服务调试复现：链尾 v15 被 v17 闸拒绝，见 knowledge/07 §2。
	// 每一步只写自己的固定目标版本，不得直接顶 model.CurrentSaveVersion。
	if _, err := service.UpgradeV7ToAuthoritySave(a.db, dbFileName); err != nil {
		log.Fatalf("v7 authority upgrade failed: %v", err)
	}
	// v8 authority saves gain the ending-chain mechanism base (escape groups,
	// pre-fall snapshots, pact fact keys, outbound signal logs).
	if _, err := service.UpgradeV8ToEndingsSave(a.db, dbFileName); err != nil {
		log.Fatalf("v8 endings upgrade failed: %v", err)
	}
	// v9 endings saves gain the preparation ledgers and top stance
	// (16 Layer 0/1); zero values keep pre-upgrade behaviour bit-identical.
	if _, err := service.UpgradeV9ToPreparationSave(a.db, dbFileName); err != nil {
		log.Fatalf("v9 preparation upgrade failed: %v", err)
	}
	// v10 preparation saves gain the out-of-silo sustenance state
	// (16 Layer 2); zero OutsideState = inactive = behaviour unchanged.
	if _, err := service.UpgradeV10ToOutsideSave(a.db, dbFileName); err != nil {
		log.Fatalf("v10 outside upgrade failed: %v", err)
	}
	// v11 outside saves gain the line information architecture state
	// (main line + reroute log); zero values are re-derived from facts.
	if _, err := service.UpgradeV11ToLineShiftsSave(a.db, dbFileName); err != nil {
		log.Fatalf("v11 line-shift upgrade failed: %v", err)
	}
	// v12 line-shift saves gain the mayor–rebel negotiation layer
	// (18 设计卷); zero state = no channel = behaviour unchanged.
	if _, err := service.UpgradeV12ToNegotiationSave(a.db, dbFileName); err != nil {
		log.Fatalf("v12 negotiation upgrade failed: %v", err)
	}
	// v13 negotiation saves gain the time-permeation state on department
	// beliefs (permeation counter + matured flag); zero = not permeated.
	if _, err := service.UpgradeV13ToPermeationSave(a.db, dbFileName); err != nil {
		log.Fatalf("v13 permeation upgrade failed: %v", err)
	}
	// v14 permeation saves gain the Silo 1 black-box learning layer (22 系列)
	// and blind-spot cultivation (23 系列): per-silo black-box/blind-spot
	// state, incident ledger, world-side stewardship ledger and switch;
	// zero state = disabled = behaviour unchanged. SafeguardRisk keeps its
	// value; only its semantics becomes the Silo 1 assignment baseline plus
	// content increments.
	if _, err := service.UpgradeV14ToBlackBoxSave(a.db, dbFileName); err != nil {
		log.Fatalf("v14 black-box upgrade failed: %v", err)
	}

	// 有状态游戏会话服务 (后端为唯一事实来源)
	a.gameService = service.NewGameService(db)
	if err := a.gameService.BootstrapContent(a.eventsFS); err != nil {
		log.Printf("failed to bootstrap content events: %v", err)
	}
	if err := a.gameService.Resume(); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("first start: no saved game found; starting fresh is normal")
		} else {
			log.Printf("saved game resume failed: %v", err)
		}
	}

	a.debugHTTPAPI = api.NewDebugHTTPServer(os.Getenv("SILO40_DEBUG_HTTP_ADDR"), debugGameAPI{App: a})
	a.debugHTTPAPI.SetLlmAPI(llmAPIAdapter{app: a})
	a.debugHTTPAPI.SetAgentAPI(agentAPIAdapter{app: a})
	a.debugHTTPAPI.SetSilo1AuditAPI(silo1AuditAPIAdapter{app: a})
	if err := a.debugHTTPAPI.Start(); err != nil {
		log.Printf("failed to start debug HTTP server: %v", err)
	}
}

// shutdown is called when the app is closing.
func (a *App) shutdown(ctx context.Context) {
	if a.debugHTTPAPI == nil {
		return
	}

	shutdownCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := a.debugHTTPAPI.Shutdown(shutdownCtx); err != nil {
		log.Printf("failed to stop debug HTTP server: %v", err)
	}
}

// ============ 游戏 API (后端驱动：数据存储 + 计算逻辑均在 Go) ============

// CreateGame 新建桌面玩家游戏：先校验当前开放的玩家职业，再初始化地堡/特工。
func (a *App) CreateGame(req model.CreateGameRequest) (*model.GameState, error) {
	if err := validatePlayerProfession(req.Profession); err != nil {
		return nil, err
	}
	return a.gameService.CreateGame(req)
}

// createDebugGame 保留本地调试、sim 与验收脚本的全职业建局能力。
// 它不是桌面玩家入口，不应绕过玩家可选职业限制。
func (a *App) createDebugGame(req model.CreateGameRequest) (*model.GameState, error) {
	return a.gameService.CreateGame(req)
}

// debugGameAPI 只覆写建局入口，其余调试操作仍复用 App。
type debugGameAPI struct{ *App }

func (a debugGameAPI) CreateGame(req model.CreateGameRequest) (*model.GameState, error) {
	return a.createDebugGame(req)
}

// GetGameState 获取当前游戏状态快照
func (a *App) GetGameState() (*model.GameState, error) {
	return a.gameService.GetState()
}

// GetPendingConsequences 只读下发后果时间轴（默认只含未结算项）。
func (a *App) GetPendingConsequences() (*model.PendingConsequences, error) {
	return a.gameService.GetPendingConsequences()
}

// GetPendingConsequencesFiltered 支持 include_resolved / since_year / since_month。
func (a *App) GetPendingConsequencesFiltered(filter model.PendingConsequenceFilter) (*model.PendingConsequences, error) {
	return a.gameService.GetPendingConsequencesFiltered(filter)
}

// GetAgendaView 只读下发由引擎策展的本月局势议程。
func (a *App) GetAgendaView() (*model.AgendaView, error) {
	return a.gameService.GetAgendaView()
}

// SaveGame persists the current settled turn so it can be resumed after restart.
func (a *App) SaveGame() error {
	return a.gameService.SaveGame()
}

// GetEventHistory 获取事件历史，供 debug 前端或工具查询
func (a *App) GetEventHistory(limit int) (*model.EventHistoryResult, error) {
	return a.gameService.GetEventHistory(limit)
}

// GetEventHistoryBefore 用 before_event_id 游标向前翻页。
func (a *App) GetEventHistoryBefore(limit int, beforeEventID uint) (*model.EventHistoryResult, error) {
	return a.gameService.GetEventHistoryBefore(limit, beforeEventID)
}

// PassTime 推进时间 months 个月 (tick 结算全部在 Go 完成)
func (a *App) PassTime(months int) (*model.TickResult, error) {
	return a.gameService.PassTime(months)
}

// BeginPassTime 入队一个时间推进操作。
func (a *App) BeginPassTime(months int) (*model.EventQueueState, error) {
	return a.gameService.BeginPassTime(months)
}

// ExecuteAction 执行玩家动作；耗时动作自动推进对应月份
func (a *App) ExecuteAction(action model.AgentAction) (*model.ActionOutcome, error) {
	return a.gameService.ExecuteAction(action)
}

// BeginAction 入队一个玩家动作。
func (a *App) BeginAction(action model.AgentAction) (*model.EventQueueState, error) {
	return a.gameService.BeginAction(action)
}

// ProcessNextEvent 处理队列中的下一个事件。
func (a *App) ProcessNextEvent() (*model.EventStepResult, error) {
	return a.gameService.ProcessNextEvent()
}

// GetEndingNarrative 获取结局叙事文案
func (a *App) GetEndingNarrative() (string, error) {
	return a.gameService.GetEndingNarrative(), nil
}

// HasActiveGame 是否有进行中的游戏会话
func (a *App) HasActiveGame() (bool, error) {
	if a.gameService == nil && a.ready != nil {
		select {
		case <-a.ready:
		case <-time.After(5 * time.Second):
			return false, fmt.Errorf("game service initialization timed out")
		}
	}
	if a.gameService == nil {
		return false, nil
	}
	return a.gameService.HasActiveGame(), nil
}

// GetAllFragments 返回全部信息碎片清单 (前端渲染共享选择器用；权威来源为后端 model，
// 避免前端维护静态副本)
func (a *App) GetAllFragments() []string {
	return model.ALL_FRAGMENTS
}

// GetFragmentLibrary 返回碎片内容库 (只读展示元数据：标题/正文/来源/指向)。
// 权威内容在 events/fragments.json，Bootstrap 期 fail-closed 装载；
// 前端用它把碎片徽章从裸键渲染为可读情报。
func (a *App) GetFragmentLibrary() ([]model.FragmentTemplateMeta, error) {
	if a.gameService == nil && a.ready != nil {
		select {
		case <-a.ready:
		case <-time.After(5 * time.Second):
			return nil, fmt.Errorf("game service initialization timed out")
		}
	}
	if a.gameService == nil {
		return nil, nil
	}
	return a.gameService.FragmentLibraryMeta(), nil
}

// GetProfessionActions 获取职业专属行动元数据 (前端渲染按钮用，不含执行逻辑)
func (a *App) GetProfessionActions(profession string) ([]model.ProfessionActionMeta, error) {
	return engine.GetProfessionActionMeta(profession), nil
}

// GetProfessionAction 获取单个职业行动元数据
func (a *App) GetProfessionAction(id string) (*model.ProfessionActionMeta, error) {
	def := engine.GetProfessionAction(id)
	if def == nil {
		return nil, nil
	}
	return &model.ProfessionActionMeta{
		ID:               def.ID,
		Profession:       def.Profession,
		Label:            def.Label,
		Description:      def.Description,
		APCost:           int(def.APCost),
		TargetType:       string(def.TargetType),
		SuspicionPenalty: def.SuspicionPenalty,
	}, nil
}

// ============ LLM 辅助 NPC 决策 (可选，默认关闭) ============

// GetLlmStatus LLM 顾问状态 (模式/参与度/日志规模/错误)。
func (a *App) GetLlmStatus() service.LlmStatus {
	return a.gameService.GetLlmStatus()
}

// GetLlmDecisions 决策审计日志 (新→旧；limit<=0 全部)。
func (a *App) GetLlmDecisions(limit int) ([]llm.DecisionLog, error) {
	return a.gameService.GetLlmDecisions(limit)
}

// SetLlmParticipation 中途切换参与度档位 (off|events|key|full)，切换记入日志。
func (a *App) SetLlmParticipation(level string) (string, error) {
	return a.gameService.SetLlmParticipation(level)
}

// SetLlmContext 中途切换上下文档位与独立开关 (与参与度正交)，切换记入日志。
func (a *App) SetLlmContext(cfg service.LlmContextConfig) (service.LlmContextConfig, error) {
	return a.gameService.SetLlmContext(cfg)
}

// llmAPIAdapter exposes the LLM surface on the debug HTTP server without
// extending the GameAPI interface.
type llmAPIAdapter struct{ app *App }

func (l llmAPIAdapter) LlmStatus() (any, error) { return l.app.GetLlmStatus(), nil }
func (l llmAPIAdapter) LlmDecisions(limit int) (any, error) {
	return l.app.GetLlmDecisions(limit)
}
func (l llmAPIAdapter) SetLlmParticipation(level string) (string, error) {
	return l.app.SetLlmParticipation(level)
}
func (l llmAPIAdapter) SetLlmContext(body []byte) (any, error) {
	var cfg service.LlmContextConfig
	if err := json.Unmarshal(body, &cfg); err != nil {
		return nil, err
	}
	return l.app.SetLlmContext(cfg)
}

// agentAPIAdapter exposes the agent-operator surface on the debug HTTP
// server: an external AI agent plays the game over these endpoints and its
// decisions are recorded for the silo40-npc-ml data pipeline.
type agentAPIAdapter struct{ app *App }

func (a agentAPIAdapter) AgentStart(body []byte) (any, error) {
	var req service.AgentStartRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, fmt.Errorf("invalid start request: %w", err)
		}
	}
	return a.app.gameService.StartAgentGame(req)
}

func (a agentAPIAdapter) AgentStep() (any, error) { return a.app.gameService.AgentStep() }

func (a agentAPIAdapter) AgentChoose(body []byte) (any, error) {
	var req service.AgentChooseRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("invalid choose request: %w", err)
	}
	return a.app.gameService.AgentChoose(req)
}

func (a agentAPIAdapter) AgentStatus() (any, error) { return a.app.gameService.AgentStatus() }

func (a agentAPIAdapter) AgentExport() (any, error) { return a.app.gameService.AgentExport() }

func (a agentAPIAdapter) AgentExportJSONL() (string, error) {
	return a.app.gameService.AgentExportJSONL()
}

// silo1AuditAPIAdapter exposes the Silo 1 black-box audit surface on the debug
// HTTP server (22 黑箱学习系列 00 卷裁决 12：决策日志是审计渠道)。刻意不经
// App 方法：wails 会把 App 方法绑定到前端，而审计日志不进玩家界面 (04 卷
// §3.d 纪律)。
type silo1AuditAPIAdapter struct{ app *App }

func (l silo1AuditAPIAdapter) Silo1BlackBoxAudit() (string, error) {
	return l.app.gameService.GetSilo1BlackBoxAudit()
}

func (a agentAPIAdapter) AgentStop() (any, error) { return a.app.gameService.AgentStop() }
