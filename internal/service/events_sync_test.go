package service

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"
)

// eventsSyncTestFS 构造带必需根级配置的内嵌内容。
func eventsSyncTestFS(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{
		"events/action_gates.json": {Data: []byte(`{"version":1}`)},
		"events/relics.json":       {Data: []byte(`{"version":1,"relics":[]}`)},
	}
	for path, content := range files {
		m["events/"+path] = &fstest.MapFile{Data: []byte(content)}
	}
	return m
}

func seedManifest(t *testing.T, path string, files map[string]string) {
	t.Helper()
	if err := saveEventsSyncManifest(path, &eventsSyncManifest{
		Version: eventsSyncManifestVersion,
		Files:   files,
	}); err != nil {
		t.Fatalf("seed manifest: %v", err)
	}
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// 核心回归：旧构建留下的机制脚本必须在新构建启动时被覆盖。
// 修复前 ensureEventsExtracted 只要 events/ 目录存在就只同步根级配置，
// 机制脚本永远停在旧版本，这条测试在旧实现上是红的。
func TestSyncExtractedEventsRefreshesStaleMechanicScripts(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")

	oldScript := "// gather v1\n"
	newScript := "// gather v2\n"
	scriptPath := filepath.Join(dir, "mechanics", "common_actions.js")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(scriptPath, []byte(oldScript), 0o644); err != nil {
		t.Fatalf("seed stale script: %v", err)
	}
	// 上次同步记录的就是 v1，说明磁盘副本没被手改过，只是旧。
	seedManifest(t, manifestPath, map[string]string{
		"mechanics/common_actions.js": hashContent([]byte(oldScript)),
	})

	res, err := syncExtractedEvents(eventsSyncTestFS(map[string]string{
		"mechanics/common_actions.js": newScript,
	}), dir, manifestPath)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if got := readFileString(t, scriptPath); got != newScript {
		t.Fatalf("stale mechanic script was not refreshed: got %q want %q", got, newScript)
	}
	if len(res.Updated) == 0 {
		t.Fatalf("sync result did not report the updated script: %+v", res)
	}
}

// 构建后被手改过的文件要保留，并明确进入 Preserved（启动日志据此点名）。
func TestSyncExtractedEventsPreservesLocalEdits(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")

	scriptPath := filepath.Join(dir, "mechanics", "common_actions.js")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	handEdited := "// 本地手改\n"
	if err := os.WriteFile(scriptPath, []byte(handEdited), 0o644); err != nil {
		t.Fatalf("seed local edit: %v", err)
	}
	seedManifest(t, manifestPath, map[string]string{
		"mechanics/common_actions.js": hashContent([]byte("// v1\n")),
	})

	res, err := syncExtractedEvents(eventsSyncTestFS(map[string]string{
		"mechanics/common_actions.js": "// v2\n",
	}), dir, manifestPath)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if got := readFileString(t, scriptPath); got != handEdited {
		t.Fatalf("local edit was overwritten: got %q", got)
	}
	if len(res.Preserved) != 1 || res.Preserved[0] != "mechanics/common_actions.js" {
		t.Fatalf("local edit was not reported as preserved: %+v", res)
	}
}

// 构建里删掉的脚本不应在 events/ 里继续被加载。
func TestSyncExtractedEventsRemovesDroppedEmbeddedScript(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")

	droppedPath := filepath.Join(dir, "rules", "dropped.js")
	if err := os.MkdirAll(filepath.Dir(droppedPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(droppedPath, []byte("// old rule\n"), 0o644); err != nil {
		t.Fatalf("seed dropped script: %v", err)
	}
	seedManifest(t, manifestPath, map[string]string{
		"rules/dropped.js": hashContent([]byte("// old rule\n")),
	})

	res, err := syncExtractedEvents(eventsSyncTestFS(nil), dir, manifestPath)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if _, err := os.Stat(droppedPath); !os.IsNotExist(err) {
		t.Fatalf("dropped script still exists: %v", err)
	}
	if len(res.Removed) != 1 || res.Removed[0] != "rules/dropped.js" {
		t.Fatalf("dropped script was not reported as removed: %+v", res)
	}
}

// 首次升级没有清单：按内嵌为准覆盖，但旧文件必须先备份，不能静默丢弃。
func TestSyncExtractedEventsLegacyBootstrapBacksUpOldCopies(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")

	scriptPath := filepath.Join(dir, "mechanics", "common_actions.js")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	oldScript := "// 上一个版本的脚本\n"
	if err := os.WriteFile(scriptPath, []byte(oldScript), 0o644); err != nil {
		t.Fatalf("seed old copy: %v", err)
	}

	newScript := "// 当前版本的脚本\n"
	res, err := syncExtractedEvents(eventsSyncTestFS(map[string]string{
		"mechanics/common_actions.js": newScript,
	}), dir, manifestPath)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if got := readFileString(t, scriptPath); got != newScript {
		t.Fatalf("legacy copy was not replaced: got %q", got)
	}
	if res.BackupDir == "" {
		t.Fatalf("legacy overwrite did not create a backup directory")
	}
	backup := filepath.Join(res.BackupDir, "mechanics", "common_actions.js")
	if got := readFileString(t, backup); got != oldScript {
		t.Fatalf("backup content mismatch: %q", got)
	}
}

// 内容一致时不应重写文件，启动只承担读取与哈希的开销。
func TestSyncExtractedEventsLeavesIdenticalFilesUntouched(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")

	script := "// 相同内容\n"
	scriptPath := filepath.Join(dir, "mechanics", "common_actions.js")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(scriptPath, []byte(script), 0o644); err != nil {
		t.Fatalf("seed script: %v", err)
	}
	oldTime := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(scriptPath, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	if _, err := syncExtractedEvents(eventsSyncTestFS(map[string]string{
		"mechanics/common_actions.js": script,
	}), dir, manifestPath); err != nil {
		t.Fatalf("sync: %v", err)
	}
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.ModTime().Equal(oldTime) {
		t.Fatalf("identical file was rewritten: mtime %v", info.ModTime())
	}
}
