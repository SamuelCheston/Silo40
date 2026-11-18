package service

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"

	"gorm.io/gorm"
)

// downgradeSaveMeta 模拟低版本存档：回退版本标记，并清空该版本之后才出现
// 的写入 (v16 的原型字段)——用当前代码建档的夹具游戏会带原型，模拟旧档必
// 须把它清掉，否则等于给旧档注入了新时代写入方。
func downgradeSaveMeta(t *testing.T, svc *GameService, version int) {
	t.Helper()
	if err := svc.db.Save(&model.SaveMeta{Key: saveMetaKey, SaveVersion: version}).Error; err != nil {
		t.Fatalf("downgrade meta: %v", err)
	}
	if version < 16 {
		if err := svc.db.Model(&model.Silo{}).Where("1 = 1").Update("archetype", "").Error; err != nil {
			t.Fatalf("strip archetype for pre-v16 save: %v", err)
		}
	}
}

// setupLegacyDB 造一份"旧档"：完整游戏数据 + 无版本标记 + 无世界层
// (v1 之前的单堡形态)。
func setupLegacyDB(t *testing.T) (string, *GameService) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟旧版本写入的存档：删掉版本标记，并把世界层还原成 v1 形态。
	if err := svc.db.Where("`key` = ?", saveMetaKey).Delete(&model.SaveMeta{}).Error; err != nil {
		t.Fatalf("strip save meta: %v", err)
	}
	if err := svc.db.Where("1 = 1").Delete(&model.World{}).Error; err != nil {
		t.Fatalf("strip worlds: %v", err)
	}
	if err := svc.db.Model(&model.Silo{}).Where("id = ?", ActiveSiloID).Update("world_id", 0).Error; err != nil {
		t.Fatalf("strip silo world link: %v", err)
	}
	return dbPath, svc
}

func assertSiloIntact(t *testing.T, svc *GameService) {
	t.Helper()
	var siloCount int64
	if err := svc.db.Model(&model.Silo{}).Count(&siloCount).Error; err != nil {
		t.Fatalf("count silos: %v", err)
	}
	if siloCount != 1 {
		t.Fatalf("silo rows changed: %d", siloCount)
	}
}

func assertV5IdentitySaveRejected(t *testing.T, dbPath string) {
	t.Helper()
	fresh := newVersionTestService(t, dbPath)
	err := fresh.Resume()
	if !errors.Is(err, ErrIncompatibleSave) {
		t.Fatalf("upgraded v5 identity save must be rejected, got: %v", err)
	}
	if !strings.Contains(err.Error(), "旧档基于旧身份模型，无法继续，请开新局") {
		t.Fatalf("v5 rejection must explain the identity break, got: %v", err)
	}
	if fresh.hasSession() {
		t.Fatal("rejected v5 save must not restore a session")
	}
}

func TestUpgradeLegacySaveSuccess(t *testing.T) {
	dbPath, svc := setupLegacyDB(t)

	upgraded, err := UpgradeLegacySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("upgrade failed: %v", err)
	}
	if !upgraded {
		t.Fatalf("expected upgrade to run for legacy save")
	}

	// 标记补写到 v1 + 升级留痕（v1→v2 由 UpgradeV1ToWorldSave 接力）。
	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing after upgrade: %v", err)
	}
	if meta.SaveVersion != legacyMarkerVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, legacyMarkerVersion)
	}
	if !meta.LegacyUpgraded {
		t.Fatalf("meta must record the legacy upgrade (LegacyUpgraded)")
	}
	if meta.UpgradedAt.IsZero() {
		t.Fatalf("meta must record the upgrade time (UpgradedAt)")
	}

	// 备份文件存在（带时间戳后缀）。
	matches, _ := filepath.Glob(dbPath + ".bak-*")
	if len(matches) != 1 {
		t.Fatalf("expected exactly one timestamped backup, got %v", matches)
	}

	// After the legacy chain reaches v5, Resume must reject the old identity model.
	upgradedV2, err := UpgradeV1ToWorldSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v1 world upgrade failed: %v", err)
	}
	if !upgradedV2 {
		t.Fatalf("expected v1 world upgrade to run after legacy upgrade")
	}
	upgradedV3, err := UpgradeV2ToTwoSiloSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v2 two-silo upgrade failed: %v", err)
	}
	if !upgradedV3 {
		t.Fatalf("expected v2 two-silo upgrade to run after v1 world upgrade")
	}
	upgradedV4, err := UpgradeV3ToFactionIdentitySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v3 faction identity upgrade failed: %v", err)
	}
	if !upgradedV4 {
		t.Fatalf("expected v3 faction identity upgrade to run after v2 two-silo upgrade")
	}
	upgradedV5, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil || !upgradedV5 {
		t.Fatalf("v4 playable world upgrade failed: upgraded=%v err=%v", upgradedV5, err)
	}
	assertV5IdentitySaveRejected(t, dbPath)
}

// TestUpgradeLegacySaveBackupFailureLeavesDBUntouched：备份阶段失败时，
// 不得写任何标记、不得产生备份，游戏数据原样。
func TestUpgradeLegacySaveBackupFailureLeavesDBUntouched(t *testing.T) {
	dbPath, svc := setupLegacyDB(t)

	// 目录变只读 → VACUUM INTO 无法落盘。测试结束恢复权限以便清理。
	dir := filepath.Dir(dbPath)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	upgraded, err := UpgradeLegacySave(svc.db, dbPath)
	if upgraded || err == nil {
		t.Fatalf("expected backup-stage failure, got upgraded=%v err=%v", upgraded, err)
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("no meta may be written on backup failure, got err=%v meta=%+v", err, meta)
	}
	assertSiloIntact(t, svc)
	matches, _ := filepath.Glob(dbPath + ".bak-*")
	if len(matches) != 0 {
		t.Fatalf("no backup may exist after backup-stage failure, got %v", matches)
	}
}

// TestUpgradeLegacySaveTransactionRollsBack：事务阶段失败必须回滚，
// 不留半迁移状态（备份已生成，可人工还原）。
func TestUpgradeLegacySaveTransactionRollsBack(t *testing.T) {
	dbPath, svc := setupLegacyDB(t)

	// 先确认备份步骤可独立成功。
	backupPath := dbPath + ".bak-test"
	if err := backupSaveFile(svc.db, backupPath); err != nil {
		t.Fatalf("backup: %v", err)
	}

	// 破坏写入目标表，让事务必然失败并回滚。
	if err := svc.db.Migrator().DropTable(&model.SaveMeta{}); err != nil {
		t.Fatalf("drop save meta table: %v", err)
	}
	if err := svc.db.Transaction(writeLegacyVersionMarker); err == nil {
		t.Fatalf("transaction must fail with meta table dropped")
	}

	// 半迁移检查：无标记残留、游戏数据原样。
	if svc.db.Migrator().HasTable(&model.SaveMeta{}) {
		var n int64
		svc.db.Table("save_metas").Count(&n)
		if n > 0 {
			t.Fatalf("failed transaction left %d meta rows behind", n)
		}
	}
	assertSiloIntact(t, svc)
}

func TestUpgradeSkipsMarkedSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "marked.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc) // persist 已写入当前版本标记

	upgraded, err := UpgradeLegacySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("marked save must be skipped without error, got: %v", err)
	}
	if upgraded {
		t.Fatalf("marked save must not be legacy-upgraded")
	}
	upgradedV2, err := UpgradeV1ToWorldSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("current-version save must be skipped without error, got: %v", err)
	}
	if upgradedV2 {
		t.Fatalf("current-version save must not be v1-upgraded")
	}
	upgradedV3, err := UpgradeV2ToTwoSiloSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("current-version save must be skipped without error, got: %v", err)
	}
	if upgradedV3 {
		t.Fatalf("current-version save must not be v2-upgraded")
	}
	upgradedV4, err := UpgradeV3ToFactionIdentitySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("current-version save must be skipped without error, got: %v", err)
	}
	if upgradedV4 {
		t.Fatalf("current-version save must not be v3-upgraded")
	}
	upgradedV5, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("current-version save must be skipped without error, got: %v", err)
	}
	if upgradedV5 {
		t.Fatalf("current-version save must not be v4-upgraded")
	}
	upgradedV8, err := UpgradeV7ToAuthoritySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("current-version save must be skipped without error, got: %v", err)
	}
	if upgradedV8 {
		t.Fatalf("current-version save must not be v7-upgraded")
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.LegacyUpgraded || !meta.UpgradedAt.IsZero() {
		t.Fatalf("marked save must not carry upgrade traces: %+v", meta)
	}
	matches, _ := filepath.Glob(dbPath + ".bak-*")
	if len(matches) != 0 {
		t.Fatalf("marked save must not produce backups, got %v", matches)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume of current-version save must succeed, got: %v", err)
	}
}

// TestUpgradeV1ToWorldSave：v1 单堡档 → v2 世界模型。升级必须：建 World 行
// (种子/时钟来自玩家堡、默认节奏、Silo 1 存活)、回填 Silo.WorldID、
// The v5 endpoint is then rejected explicitly rather than treated as resumable.
func TestUpgradeV1ToWorldSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v1world.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)

	// 把 v2 存档降级回 v1 形态：删 World 行、清 Silo.WorldID、版本标记回 1。
	if err := svc.db.Where("1 = 1").Delete(&model.World{}).Error; err != nil {
		t.Fatalf("strip worlds: %v", err)
	}
	if err := svc.db.Model(&model.Silo{}).Where("id = ?", ActiveSiloID).Update("world_id", 0).Error; err != nil {
		t.Fatalf("strip silo world link: %v", err)
	}
	downgradeSaveMeta(t, svc, 1)

	upgraded, err := UpgradeV1ToWorldSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v1 world upgrade failed: %v", err)
	}
	if !upgraded {
		t.Fatalf("expected v1 world upgrade to run")
	}

	var world model.World
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("world row missing after upgrade: %v", err)
	}
	var silo model.Silo
	if err := svc.db.First(&silo, ActiveSiloID).Error; err != nil {
		t.Fatalf("silo missing after upgrade: %v", err)
	}
	if world.Seed != silo.RNGSeed {
		t.Errorf("world seed %d != silo rng seed %d", world.Seed, silo.RNGSeed)
	}
	if world.CurrentYear != silo.CurrentYear || world.CurrentMonth != silo.CurrentMonth {
		t.Errorf("world clock %d-%d != silo clock %d-%d",
			world.CurrentYear, world.CurrentMonth, silo.CurrentYear, silo.CurrentMonth)
	}
	if world.PlayerSiloID != ActiveSiloID {
		t.Errorf("world player silo = %d, want %d", world.PlayerSiloID, ActiveSiloID)
	}
	if world.Pacing != model.DefaultWorldPacing() {
		t.Errorf("world pacing = %+v, want defaults", world.Pacing)
	}
	if !world.Silo1.Alive || world.Silo1.OrderPhase != "DORMANT" {
		t.Errorf("world silo1 state = %+v, want alive DORMANT", world.Silo1)
	}
	if len(world.Topology) != 0 {
		t.Errorf("world topology must start empty, got %v", world.Topology)
	}
	if silo.WorldID != ActiveWorldID {
		t.Errorf("silo.WorldID = %d, want %d", silo.WorldID, ActiveWorldID)
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.SaveVersion != worldModelSaveVersion {
		t.Fatalf("meta version after v1→v2 = %d, want %d", meta.SaveVersion, worldModelSaveVersion)
	}
	matches, _ := filepath.Glob(dbPath + ".bak-*")
	if len(matches) != 1 {
		t.Fatalf("expected exactly one timestamped backup after v1→v2, got %v", matches)
	}

	// 接力 v2 → v3 (双地堡)：回填特工堡归属与跨堡队列/世界 flag，版本升到 3。
	upgradedV3, err := UpgradeV2ToTwoSiloSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v2 two-silo upgrade failed: %v", err)
	}
	if !upgradedV3 {
		t.Fatalf("expected v2 two-silo upgrade to run")
	}
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing after v3: %v", err)
	}
	if meta.SaveVersion != twoSiloSaveVersion {
		t.Fatalf("meta version after v2→v3 = %d, want %d", meta.SaveVersion, twoSiloSaveVersion)
	}
	var agent model.Agent
	if err := svc.db.First(&agent, ActiveAgentID).Error; err != nil {
		t.Fatalf("agent missing: %v", err)
	}
	if agent.SiloID != ActiveSiloID {
		t.Fatalf("agent.SiloID = %d, want %d (v2→v3 backfill)", agent.SiloID, ActiveSiloID)
	}

	// 接力 v3 → v4 (派系持久身份)：回填 Stance/Memory/Demands，版本升到当前。
	upgradedV4, err := UpgradeV3ToFactionIdentitySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v3 faction identity upgrade failed: %v", err)
	}
	if !upgradedV4 {
		t.Fatalf("expected v3 faction identity upgrade to run")
	}
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing after v4: %v", err)
	}
	if meta.SaveVersion != factionIdentitySaveVersion {
		t.Fatalf("meta version after v3→v4 = %d, want %d", meta.SaveVersion, factionIdentitySaveVersion)
	}
	upgradedV5, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil || !upgradedV5 {
		t.Fatalf("v4 playable world upgrade failed: upgraded=%v err=%v", upgradedV5, err)
	}

	assertV5IdentitySaveRejected(t, dbPath)
}

// TestUpgradeV2ToTwoSiloSave：v2 世界模型档 → v3 双地堡。升级必须回填玩家
// 特工 SiloID、初始化跨堡队列与世界 flag、版本升到当前、生成备份；升级后
// The final v5 save must be rejected by v6 Resume.
func TestUpgradeV2ToTwoSiloSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v2two.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)

	// 把 v3 存档降级回 v2 形态：版本标记回 2、清特工堡归属。
	downgradeSaveMeta(t, svc, worldModelSaveVersion)
	if err := svc.db.Model(&model.Agent{}).Where("id = ?", ActiveAgentID).Update("silo_id", 0).Error; err != nil {
		t.Fatalf("strip agent silo link: %v", err)
	}

	upgraded, err := UpgradeV2ToTwoSiloSave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v2 two-silo upgrade failed: %v", err)
	}
	if !upgraded {
		t.Fatalf("expected v2 two-silo upgrade to run")
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.SaveVersion != twoSiloSaveVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, twoSiloSaveVersion)
	}
	var agent model.Agent
	if err := svc.db.First(&agent, ActiveAgentID).Error; err != nil {
		t.Fatalf("agent missing: %v", err)
	}
	if agent.SiloID != ActiveSiloID {
		t.Fatalf("agent.SiloID = %d, want %d", agent.SiloID, ActiveSiloID)
	}
	var world model.World
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("world missing: %v", err)
	}
	if world.CrossQueue == nil || world.Flags == nil {
		t.Fatalf("world cross-queue/flags must be initialized, got %+v", world)
	}
	matches, _ := filepath.Glob(dbPath + ".bak-*v3twosilo")
	if len(matches) != 1 {
		t.Fatalf("expected exactly one v3 backup, got %v", matches)
	}

	// Chain through v4 and v5, then assert the explicit v6 rejection.
	upgradedV4, err := UpgradeV3ToFactionIdentitySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v3 faction identity upgrade failed: %v", err)
	}
	if !upgradedV4 {
		t.Fatalf("expected v3 faction identity upgrade to run")
	}
	upgradedV5, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil || !upgradedV5 {
		t.Fatalf("v4 playable world upgrade failed: upgraded=%v err=%v", upgradedV5, err)
	}

	assertV5IdentitySaveRejected(t, dbPath)
}

// TestUpgradeV3ToFactionIdentitySave：v3 双地堡档 → v4 派系持久身份。升级必须
// 回填 Stance/Memory/Demands (由旧签名派生)、保留既有派系 ID、版本升到当前、
// Backups and faction fields remain intact, but the resulting v5 save is not resumable.
func TestUpgradeV3ToFactionIdentitySave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v3faction.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 推进一个月，确保至少存在无阵营桶以外的派系状态可观察。
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("pass time: %v", err)
	}
	if err := svc.persist(); err != nil {
		t.Fatalf("persist: %v", err)
	}
	// 确定性插入一个政治派系行 (v3 形态：无身份字段)，保证回填路径被覆盖。
	// 必须在 persist 之后插入：persist 是整图替换式落库。
	politicalFaction := model.Faction{
		SiloID:      ActiveSiloID,
		Name:        "High Proforeign Circle",
		Signature:   "pro_foreign:High|drive:care",
		Tags:        []string{"pro_foreign:High", "drive:care"},
		MemberCount: 500,
	}
	if err := svc.db.Create(&politicalFaction).Error; err != nil {
		t.Fatalf("seed political faction: %v", err)
	}

	// 降级回 v3 形态：版本标记回 3，清空派系身份字段 (模拟旧档无这些列值)。
	downgradeSaveMeta(t, svc, twoSiloSaveVersion)
	if err := svc.db.Model(&model.Faction{}).Where("1 = 1").
		Updates(map[string]interface{}{"stance": "", "memory": nil, "demands": nil}).Error; err != nil {
		t.Fatalf("strip faction identity fields: %v", err)
	}

	upgraded, err := UpgradeV3ToFactionIdentitySave(svc.db, dbPath)
	if err != nil {
		t.Fatalf("v3 faction identity upgrade failed: %v", err)
	}
	if !upgraded {
		t.Fatalf("expected v3 faction identity upgrade to run")
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.SaveVersion != factionIdentitySaveVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, factionIdentitySaveVersion)
	}
	var factions []model.Faction
	if err := svc.db.Find(&factions).Error; err != nil {
		t.Fatalf("load factions: %v", err)
	}
	if len(factions) == 0 {
		t.Fatalf("expected faction rows")
	}
	for _, f := range factions {
		if len(f.Memory) == 0 || f.Memory[0] != "upgraded:from_v3" {
			t.Fatalf("faction %d memory not backfilled: %v", f.ID, f.Memory)
		}
		if f.Signature != "special:unaffiliated" {
			if f.Stance == "" {
				t.Fatalf("political faction %d stance not backfilled (signature %q)", f.ID, f.Signature)
			}
			if len(f.Demands) == 0 {
				t.Fatalf("political faction %d demands not backfilled (signature %q)", f.ID, f.Signature)
			}
		}
	}
	matches, _ := filepath.Glob(dbPath + ".bak-*v4faction")
	if len(matches) != 1 {
		t.Fatalf("expected exactly one v4 backup, got %v", matches)
	}
	upgradedV5, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil || !upgradedV5 {
		t.Fatalf("v4 playable world upgrade failed: upgraded=%v err=%v", upgradedV5, err)
	}

	assertV5IdentitySaveRejected(t, dbPath)
}

func TestUpgradeV4ToPlayableWorldSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v4playable.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	var factionsBefore []model.Faction
	if err := svc.db.Find(&factionsBefore).Error; err != nil {
		t.Fatalf("load factions: %v", err)
	}
	var world model.World
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("load world: %v", err)
	}
	world.Silo1.Operations = nil
	world.StationOps.Operations = nil
	world.HistoryImpacts = nil
	if err := svc.db.Save(&world).Error; err != nil {
		t.Fatalf("strip playable fields: %v", err)
	}
	downgradeSaveMeta(t, svc, factionIdentitySaveVersion)

	upgraded, err := UpgradeV4ToPlayableWorldSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v4 playable world upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("load upgraded meta: %v", err)
	}
	if meta.SaveVersion != playableWorldSaveVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, playableWorldSaveVersion)
	}
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("reload world: %v", err)
	}
	if world.Silo1.Operations == nil || world.StationOps.Operations == nil || world.HistoryImpacts == nil {
		t.Fatal("v5 playable fields were not initialized")
	}
	var factionsAfter []model.Faction
	if err := svc.db.Find(&factionsAfter).Error; err != nil {
		t.Fatalf("reload factions: %v", err)
	}
	if !reflect.DeepEqual(factionsBefore, factionsAfter) {
		t.Fatal("v4 -> v5 changed faction rows")
	}
	var siloCount int64
	if err := svc.db.Model(&model.Silo{}).Count(&siloCount).Error; err != nil || siloCount != 1 {
		t.Fatalf("v4 -> v5 changed silo composition: count=%d err=%v", siloCount, err)
	}
	matches, _ := filepath.Glob(dbPath + ".bak-*v5playable")
	if len(matches) != 1 {
		t.Fatalf("expected one v5 backup, got %v", matches)
	}
	assertV5IdentitySaveRejected(t, dbPath)
}

func TestUpgradeV4ToPlayableWorldTransactionRollsBack(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v5rollback.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	var world model.World
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("load world: %v", err)
	}
	world.Silo1.Operations = nil
	world.StationOps.Operations = nil
	world.HistoryImpacts = nil
	if err := svc.db.Save(&world).Error; err != nil {
		t.Fatalf("strip playable fields: %v", err)
	}
	downgradeSaveMeta(t, svc, factionIdentitySaveVersion)
	if err := backupSaveFile(svc.db, dbPath+".bak-test"); err != nil {
		t.Fatalf("backup: %v", err)
	}
	if err := svc.db.Migrator().DropTable(&model.SaveMeta{}); err != nil {
		t.Fatalf("drop save meta: %v", err)
	}
	if err := svc.db.Transaction(upgradeV4ToPlayableWorld); err == nil {
		t.Fatal("transaction must fail with save meta table dropped")
	}
	if err := svc.db.First(&world, ActiveWorldID).Error; err != nil {
		t.Fatalf("reload world: %v", err)
	}
	if world.Silo1.Operations != nil || world.StationOps.Operations != nil || world.HistoryImpacts != nil {
		t.Fatal("failed v5 transaction left partial world changes")
	}
}

func TestResumeStillRejectsHigherVersion(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "future.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	if err := svc.db.Save(&model.SaveMeta{Key: saveMetaKey, SaveVersion: model.CurrentSaveVersion + 1}).Error; err != nil {
		t.Fatalf("bump meta: %v", err)
	}

	// 更高版本不触发升级（原样跳过），仍由 Resume 显式拒绝。
	upgraded, err := UpgradeLegacySave(svc.db, dbPath)
	if upgraded || err != nil {
		t.Fatalf("higher-version save must be skipped as-is, got upgraded=%v err=%v", upgraded, err)
	}
	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); !errors.Is(err, ErrIncompatibleSave) {
		t.Fatalf("expected ErrIncompatibleSave for higher version, got: %v", err)
	}
}

// v9 → v10：准备账本与顶层立场空起步。新字段在 v9 时代没有任何写入方，
// 升级不回填推测状态；回读校验账本为空、立场零值=阻挠，升级后行为逐位不变。
func TestUpgradeV9ToPreparationSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v10preparation.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟 v9 存档：只回退版本标记 (新字段零值即 v9 语义)。
	downgradeSaveMeta(t, svc, endingsSaveVersion)

	upgraded, err := UpgradeV9ToPreparationSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v10 preparation upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v10preparation")
	if len(backups) != 1 {
		t.Fatalf("expected one preparation backup, got %v", backups)
	}

	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos: %v", err)
	}
	for i := range silos {
		silo := &silos[i]
		if silo.EscapePrep.Initialized || len(silo.EscapePrep.PlanRoles) != 0 ||
			silo.EscapePrep.SuitsFunctional != 0 || silo.EscapePrep.PrepExposure != 0 {
			t.Fatalf("silo %d gained escape preparation during migration: %+v", silo.ID, silo.EscapePrep)
		}
		if len(silo.SpilloverPrep.Channels) != 0 || silo.SpilloverPrep.PackageQuality != 0 {
			t.Fatalf("silo %d gained spillover preparation during migration: %+v", silo.ID, silo.SpilloverPrep)
		}
		if silo.TopStance.Initialized || silo.TopStance.Guarantee != 0 {
			t.Fatalf("silo %d gained stance state during migration: %+v", silo.ID, silo.TopStance)
		}
		if got := silo.TopStance.MayorStance(); got != model.TopStanceBlock {
			t.Fatalf("silo %d stance zero value = %q, want block", silo.ID, got)
		}
	}

	// 启动链继续 v10 → v11 → v12 → v13 → v14 → v15，Resume 才接受存档。
	upgradedV11, err := UpgradeV10ToOutsideSave(svc.db, dbPath)
	if err != nil || !upgradedV11 {
		t.Fatalf("v10 outside upgrade failed: upgraded=%v err=%v", upgradedV11, err)
	}
	upgradedV12, err := UpgradeV11ToLineShiftsSave(svc.db, dbPath)
	if err != nil || !upgradedV12 {
		t.Fatalf("v11 line-shift upgrade failed: upgraded=%v err=%v", upgradedV12, err)
	}
	upgradedV13, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || !upgradedV13 {
		t.Fatalf("v12 negotiation upgrade failed: upgraded=%v err=%v", upgradedV13, err)
	}
	upgradedV14, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgradedV14 {
		t.Fatalf("v13 permeation upgrade failed: upgraded=%v err=%v", upgradedV14, err)
	}
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v15 save: %v", err)
	}

	again, err := UpgradeV9ToPreparationSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip v9 migration: upgraded=%v err=%v", again, err)
	}
}

// v10 → v11：堡外维持状态空起步。新字段在 v10 时代没有任何写入方，
// 升级不回填推测状态；回读校验 OutsideState 未激活，升级后行为逐位不变。
func TestUpgradeV10ToOutsideSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v11outside.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟 v10 存档：只回退版本标记 (新字段零值即 v10 语义)。
	downgradeSaveMeta(t, svc, 10)

	upgraded, err := UpgradeV10ToOutsideSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v11 outside upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v11outside")
	if len(backups) != 1 {
		t.Fatalf("expected one outside backup, got %v", backups)
	}

	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos: %v", err)
	}
	for i := range silos {
		outside := silos[i].EscapedGroup.Outside
		if outside.Active || outside.MonthsOut != 0 || outside.SuppliesLeft != 0 ||
			outside.Tracking != "" || outside.DemiseCause != "" {
			t.Fatalf("silo %d gained outside sustenance state during migration: %+v", silos[i].ID, outside)
		}
	}

	// 启动链继续 v11 → v12 → v13 → v14 → v15，Resume 才接受存档。
	upgradedV12, err := UpgradeV11ToLineShiftsSave(svc.db, dbPath)
	if err != nil || !upgradedV12 {
		t.Fatalf("v11 line-shift upgrade failed: upgraded=%v err=%v", upgradedV12, err)
	}
	upgradedV13, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || !upgradedV13 {
		t.Fatalf("v12 negotiation upgrade failed: upgraded=%v err=%v", upgradedV13, err)
	}
	upgradedV14, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgradedV14 {
		t.Fatalf("v13 permeation upgrade failed: upgraded=%v err=%v", upgradedV14, err)
	}
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v15 save: %v", err)
	}

	again, err := UpgradeV10ToOutsideSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip migration: upgraded=%v err=%v", again, err)
	}
}

// v11 → v12：线信息架构空起步。主线与改道日志由当前里程碑事实确定性重推，
// 升级不回填推测状态；回读校验 World 主线为空、改道日志为零，升级后行为逐位不变。
func TestUpgradeV11ToLineShiftsSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v12lineshift.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟 v11 存档：只回退版本标记 (新字段零值即 v11 语义)。
	downgradeSaveMeta(t, svc, 11)

	upgraded, err := UpgradeV11ToLineShiftsSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v12 line-shift upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v12lineshift")
	if len(backups) != 1 {
		t.Fatalf("expected one line-shift backup, got %v", backups)
	}

	var worlds []model.World
	if err := svc.db.Order("id ASC").Find(&worlds).Error; err != nil {
		t.Fatalf("reload worlds: %v", err)
	}
	for i := range worlds {
		if worlds[i].MainLine != "" || len(worlds[i].LineShifts) != 0 {
			t.Fatalf("world %d gained line-shift state during migration: %+v", worlds[i].ID, worlds[i])
		}
	}

	// 启动链继续 v12 → v13 → v14 → v15，Resume 才接受存档。
	upgradedV13, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || !upgradedV13 {
		t.Fatalf("v12 negotiation upgrade failed: upgraded=%v err=%v", upgradedV13, err)
	}
	upgradedV14, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgradedV14 {
		t.Fatalf("v13 permeation upgrade failed: upgraded=%v err=%v", upgradedV14, err)
	}
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v15 save: %v", err)
	}

	again, err := UpgradeV11ToLineShiftsSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip migration: upgraded=%v err=%v", again, err)
	}
}

// v12 → v13：谈判/妥协层空起步。新字段在 v12 时代没有任何写入方，
// 升级不回填推测状态；回读校验谈判状态为零 (无信道)，升级后行为逐位不变
// (未开信道的运行不消耗任何新 RNG)。
func TestUpgradeV12ToNegotiationSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v13negotiation.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟 v12 存档：只回退版本标记 (新字段零值即 v12 语义)。
	downgradeSaveMeta(t, svc, 12)

	upgraded, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v13 negotiation upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v13negotiation")
	if len(backups) != 1 {
		t.Fatalf("expected one negotiation backup, got %v", backups)
	}

	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos: %v", err)
	}
	for i := range silos {
		negotiation := silos[i].Negotiation
		if negotiation.Initialized || negotiation.ChannelOpen || negotiation.Rounds != 0 ||
			negotiation.MayorDisposition != "" || negotiation.MayorPath != "" ||
			negotiation.OfferOnTable || negotiation.CompromiseEstablished ||
			negotiation.Takeover != "" || negotiation.Closed || len(negotiation.Log) != 0 {
			t.Fatalf("silo %d gained negotiation state during migration: %+v", silos[i].ID, negotiation)
		}
		if negotiation.NegotiationActive() {
			t.Fatalf("silo %d negotiation zero value must be inactive", silos[i].ID)
		}
	}

	// 启动链继续 v13 → v14 → v15，Resume 才接受存档。
	upgradedV14, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgradedV14 {
		t.Fatalf("v13 permeation upgrade failed: upgraded=%v err=%v", upgradedV14, err)
	}
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v15 save: %v", err)
	}

	again, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip v12 migration: upgraded=%v err=%v", again, err)
	}
}

// v13 → v14：时间渗透状态零值起步 (18-time-permeation §3.1)。渗透计数与成熟
// 标记在 v13 时代没有任何写入方，升级不回填推测进度——零值 = 未渗透 = 旧档
// "信念门未达成"的口径；回读校验部门信念未获得任何渗透状态，部门数不变。
func TestUpgradeV13ToPermeationSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v14permeation.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 给玩家堡的一个部门种一条过地板信念：升级必须原样保留 B，只让渗透
	// 字段以零值落盘 (不回填推测进度)。
	if err := svc.db.Model(&model.Profession{}).Where("id = ?", svc.silo.Professions[0].ID).
		Update("beliefs", `[{"fact_id":"IT_1","b":0.55,"obs_count":1}]`).Error; err != nil {
		t.Fatalf("seed department belief: %v", err)
	}
	// 模拟 v13 存档：只回退版本标记 (新字段零值即 v13 语义)。
	downgradeSaveMeta(t, svc, 13)

	upgraded, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v14 permeation upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v14permeation")
	if len(backups) != 1 {
		t.Fatalf("expected one permeation backup, got %v", backups)
	}

	var professions []model.Profession
	if err := svc.db.Order("silo_id ASC, id ASC").Find(&professions).Error; err != nil {
		t.Fatalf("reload professions: %v", err)
	}
	seeded := 0
	for i := range professions {
		for _, belief := range professions[i].Beliefs {
			if belief.PermeationCounter != 0 || belief.Matured {
				t.Fatalf("profession %d fact %s gained permeation state during migration: %+v",
					professions[i].ID, belief.FactID, belief)
			}
			if belief.FactID == "IT_1" {
				seeded++
				if belief.B != 0.55 || belief.ObsCount != 1 {
					t.Fatalf("seeded belief content changed during migration: %+v", belief)
				}
			}
		}
	}
	if seeded != 1 {
		t.Fatalf("seeded belief lost during migration: found %d", seeded)
	}

	// 启动链继续 v14 → v15，Resume 才接受存档。
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v15 save: %v", err)
	}

	again, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip migration: upgraded=%v err=%v", again, err)
	}
}

// v14 → v15：黑箱学习层 + 盲区经营零值起步 (22-01 §8、23-04 §1.5)。黑箱/盲区
// 状态在 v14 时代没有任何写入方，升级不回填推测状态：新字段零值 = 未启用 =
// 旧档逐位不变 (开关关闭 → 黑箱回合跳过、零 RNG 消耗；盲区零覆盖 → 观测注入
// 恒等映射)。SafeguardRisk 数值逐堡不动 (自此语义为「1 号指派基线 + 内容
// 增量」)。三堡档：升级、备份、既有字段无损、Resume 成功、重复升级跳过。
func TestUpgradeV14ToBlackBoxSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v15blackbox.db")
	svc := newVersionTestService(t, dbPath)
	if _, err := svc.CreateGame(threeSiloRequest(215)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	// 给多堡种不同的风险度累积值：升级必须数值不动。
	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("load silos: %v", err)
	}
	if len(silos) != 3 {
		t.Fatalf("expected three silos, got %d", len(silos))
	}
	legacyRisk := map[uint]float64{}
	for i := range silos {
		risk := 0.13 + float64(i)*0.21
		legacyRisk[silos[i].ID] = risk
		if err := svc.db.Model(&model.Silo{}).Where("id = ?", silos[i].ID).
			Update("safeguard_risk", risk).Error; err != nil {
			t.Fatalf("seed safeguard risk: %v", err)
		}
		silos[i].SafeguardRisk = risk
	}
	// 既有字段快照：升级后必须无损。
	siloBefore := map[uint]model.Silo{}
	for i := range silos {
		siloBefore[silos[i].ID] = silos[i]
	}
	var worldBefore model.World
	if err := svc.db.First(&worldBefore, ActiveWorldID).Error; err != nil {
		t.Fatalf("load world before upgrade: %v", err)
	}
	// 模拟 v14 存档：只回退版本标记 (新字段零值即 v14 语义)，并清掉 v16 原型。
	downgradeSaveMeta(t, svc, 14)

	upgraded, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v15 black-box upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v15blackbox")
	if len(backups) != 1 {
		t.Fatalf("expected one black-box backup, got %v", backups)
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.SaveVersion != blackBoxSaveVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, blackBoxSaveVersion)
	}

	var worlds []model.World
	if err := svc.db.Order("id ASC").Find(&worlds).Error; err != nil {
		t.Fatalf("reload worlds: %v", err)
	}
	for i := range worlds {
		if worlds[i].Silo1BlackBoxEnabled || worlds[i].Silo1Stewardship.Initialized {
			t.Fatalf("world %d gained black-box/stewardship state during migration: %+v",
				worlds[i].ID, worlds[i].Silo1Stewardship)
		}
	}

	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos: %v", err)
	}
	if len(silos) != len(siloBefore) {
		t.Fatalf("silo count changed: %d", len(silos))
	}
	for i := range silos {
		silo := &silos[i]
		before := siloBefore[silo.ID]
		if silo.Name != before.Name || silo.TotalPopulation != before.TotalPopulation ||
			silo.Legitimacy != before.Legitimacy || silo.MayorLegitimacy() != before.MayorLegitimacy() ||
			silo.CurrentYear != before.CurrentYear || silo.CurrentMonth != before.CurrentMonth {
			t.Fatalf("silo %d existing fields changed during migration: before=%+v after=%+v",
				silo.ID, before, *silo)
		}
		if !reflect.DeepEqual(silo.BlackBox, model.Silo1BlackBoxState{}) {
			t.Fatalf("silo %d gained black-box state during migration: %+v", silo.ID, silo.BlackBox)
		}
		if !reflect.DeepEqual(silo.BlindSpot, model.BlindSpotCultivationState{}) {
			t.Fatalf("silo %d gained blind-spot state during migration: %+v", silo.ID, silo.BlindSpot)
		}
		if len(silo.SafeguardIncidents) != 0 {
			t.Fatalf("silo %d gained safeguard incidents during migration: %+v", silo.ID, silo.SafeguardIncidents)
		}
		if silo.SafeguardRisk != legacyRisk[silo.ID] {
			t.Fatalf("silo %d SafeguardRisk changed during migration: got %v want %v (数值不动，自此语义为「1 号指派基线 + 内容增量」)",
				silo.ID, silo.SafeguardRisk, legacyRisk[silo.ID])
		}
	}

	// 启动链继续 v15 → v16 (开局可变性)，Resume 才接受存档。
	if upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath); err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v16 save: %v", err)
	}

	again, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v15 save must skip migration: upgraded=%v err=%v", again, err)
	}
}

// v15 → v16：驻地原型标识空起步 (19-opening-variability §3.3)。原型是建档时
// 写入的既成事实，v15 时代没有任何写入方，升级不回填推测档位——零值 = 无原
// 型 = 旧档行为逐位不变；回读校验所有堡原型字段为空、堡数不变，且黑箱层状态
// (v15 已启用/未启用) 原样保留。
func TestUpgradeV15ToOpeningSave(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v16opening.db")
	svc := newVersionTestService(t, dbPath)
	createVersionTestGame(t, svc)
	// 模拟 v15 存档：只回退版本标记，并清空 v16 才出现的原型字段。
	downgradeSaveMeta(t, svc, 15)

	upgraded, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgraded {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgraded, err)
	}
	backups, _ := filepath.Glob(dbPath + ".bak-*-v16opening")
	if len(backups) != 1 {
		t.Fatalf("expected one opening backup, got %v", backups)
	}

	var meta model.SaveMeta
	if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
		t.Fatalf("meta missing: %v", err)
	}
	if meta.SaveVersion != openingSaveVersion {
		t.Fatalf("meta version = %d, want %d", meta.SaveVersion, openingSaveVersion)
	}

	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos: %v", err)
	}
	for i := range silos {
		if silos[i].Archetype != "" {
			t.Fatalf("silo %d gained archetype %q during migration", silos[i].ID, silos[i].Archetype)
		}
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume migrated v16 save: %v", err)
	}
	// 零值原型 = 无原型：读档后月度权威推进读默认配置，行为逐位不变。
	if got := engine.AuthorityConfigFor(fresh.silo); got != engine.DefaultAuthorityConfig() {
		t.Fatalf("zero archetype must read default authority config, got %+v", got)
	}

	again, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v16 save must skip migration: upgraded=%v err=%v", again, err)
	}
}

// 迁移链连续性：v12 存档一路升到 v16 (v12→v13→v14→v15→v16 逐跳断言)，证明
// 前置迁移器 (谈判层/时间渗透/黑箱层) 未被破坏——每一跳都真实执行、写入各自的
// 固定目标版本，且各自的新字段保持零值语义；SafeguardRisk 逐跳数值不动；
// 四跳各留一份带后缀的备份；全程结束后 Resume 接受存档。
func TestUpgradeChainV12ToV16Continuous(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v12to16chain.db")
	svc := newVersionTestService(t, dbPath)
	if _, err := svc.CreateGame(threeSiloRequest(226)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	// 给多堡种不同的风险度：逐跳升到 v15 都必须数值不动。
	var silos []model.Silo
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("load silos: %v", err)
	}
	legacyRisk := map[uint]float64{}
	for i := range silos {
		risk := 0.07 + float64(i)*0.19
		legacyRisk[silos[i].ID] = risk
		if err := svc.db.Model(&model.Silo{}).Where("id = ?", silos[i].ID).
			Update("safeguard_risk", risk).Error; err != nil {
			t.Fatalf("seed safeguard risk: %v", err)
		}
	}
	assertMetaVersion := func(want int) {
		t.Helper()
		var meta model.SaveMeta
		if err := svc.db.First(&meta, "`key` = ?", saveMetaKey).Error; err != nil {
			t.Fatalf("meta missing at version %d: %v", want, err)
		}
		if meta.SaveVersion != want {
			t.Fatalf("meta version = %d, want %d", meta.SaveVersion, want)
		}
	}
	assertRisksIntact := func(stage string) {
		t.Helper()
		var current []model.Silo
		if err := svc.db.Order("id ASC").Find(&current).Error; err != nil {
			t.Fatalf("reload silos at %s: %v", stage, err)
		}
		for i := range current {
			if current[i].SafeguardRisk != legacyRisk[current[i].ID] {
				t.Fatalf("silo %d SafeguardRisk changed at %s: got %v want %v",
					current[i].ID, stage, current[i].SafeguardRisk, legacyRisk[current[i].ID])
			}
		}
	}
	// 模拟 v12 存档：只回退版本标记 (v13/v14/v15 新字段零值即 v12 语义)，
	// 并清掉 v16 原型 (当前代码建档会写入原型，旧档不应带)。
	downgradeSaveMeta(t, svc, 12)

	// 跳一：v12 → v13 (谈判层)：谈判状态零值 = 无信道。
	upgradedV13, err := UpgradeV12ToNegotiationSave(svc.db, dbPath)
	if err != nil || !upgradedV13 {
		t.Fatalf("v12 negotiation upgrade failed: upgraded=%v err=%v", upgradedV13, err)
	}
	assertMetaVersion(negotiationSaveVersion)
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos after v13: %v", err)
	}
	for i := range silos {
		if silos[i].Negotiation.NegotiationActive() {
			t.Fatalf("silo %d negotiation zero value must be inactive after v12→v13", silos[i].ID)
		}
	}
	assertRisksIntact("v12→v13")

	// 跳二：v13 → v14 (时间渗透)：渗透计数与成熟标记零值 = 未渗透。
	upgradedV14, err := UpgradeV13ToPermeationSave(svc.db, dbPath)
	if err != nil || !upgradedV14 {
		t.Fatalf("v13 permeation upgrade failed: upgraded=%v err=%v", upgradedV14, err)
	}
	assertMetaVersion(permeationSaveVersion)
	var professions []model.Profession
	if err := svc.db.Order("silo_id ASC, id ASC").Find(&professions).Error; err != nil {
		t.Fatalf("reload professions after v14: %v", err)
	}
	for i := range professions {
		for _, belief := range professions[i].Beliefs {
			if belief.PermeationCounter != 0 || belief.Matured {
				t.Fatalf("profession %d fact %s gained permeation state after v13→v14: %+v",
					professions[i].ID, belief.FactID, belief)
			}
		}
	}
	assertRisksIntact("v13→v14")

	// 跳三：v14 → v15 (黑箱学习层 + 盲区经营)：新字段零值 = 未启用。
	upgradedV15, err := UpgradeV14ToBlackBoxSave(svc.db, dbPath)
	if err != nil || !upgradedV15 {
		t.Fatalf("v14 black-box upgrade failed: upgraded=%v err=%v", upgradedV15, err)
	}
	assertMetaVersion(blackBoxSaveVersion)
	var worlds []model.World
	if err := svc.db.Order("id ASC").Find(&worlds).Error; err != nil {
		t.Fatalf("reload worlds after v15: %v", err)
	}
	for i := range worlds {
		if worlds[i].Silo1BlackBoxEnabled || worlds[i].Silo1Stewardship.Initialized {
			t.Fatalf("world %d gained black-box/stewardship state after v14→v15: %+v",
				worlds[i].ID, worlds[i].Silo1Stewardship)
		}
	}
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos after v15: %v", err)
	}
	for i := range silos {
		if !reflect.DeepEqual(silos[i].BlackBox, model.Silo1BlackBoxState{}) ||
			!reflect.DeepEqual(silos[i].BlindSpot, model.BlindSpotCultivationState{}) ||
			len(silos[i].SafeguardIncidents) != 0 {
			t.Fatalf("silo %d gained black-box/blind-spot state after v14→v15: blackbox=%+v blindspot=%+v",
				silos[i].ID, silos[i].BlackBox, silos[i].BlindSpot)
		}
	}
	assertRisksIntact("v14→v15")

	// 跳四：v15 → v16 (开局可变性 / 驻地原型)：原型字段零值 = 无原型。
	upgradedV16, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || !upgradedV16 {
		t.Fatalf("v15 opening upgrade failed: upgraded=%v err=%v", upgradedV16, err)
	}
	assertMetaVersion(openingSaveVersion)
	if err := svc.db.Order("id ASC").Find(&silos).Error; err != nil {
		t.Fatalf("reload silos after v16: %v", err)
	}
	for i := range silos {
		if silos[i].Archetype != "" {
			t.Fatalf("silo %d gained archetype %q after v15→v16", silos[i].ID, silos[i].Archetype)
		}
	}
	assertRisksIntact("v15→v16")

	// 四跳各自留一份带后缀的备份。
	for _, suffix := range []string{"v13negotiation", "v14permeation", "v15blackbox", "v16opening"} {
		matches, _ := filepath.Glob(dbPath + ".bak-*-" + suffix)
		if len(matches) != 1 {
			t.Fatalf("expected one %s backup, got %v", suffix, matches)
		}
	}

	fresh := newVersionTestService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume v12→v16 chain-migrated save: %v", err)
	}

	again, err := UpgradeV15ToOpeningSave(svc.db, dbPath)
	if err != nil || again {
		t.Fatalf("v16 save must skip migration: upgraded=%v err=%v", again, err)
	}
}
