#!/usr/bin/env bash
# 整仓验收入口：build / vet / test 三项全过才算「全绿」。
# 单包通过（例如只跑 go test ./internal/service）不算验收通过。
#
# 用法：
#   ./scripts/verify-all.sh
#
# 说明：
#   - 三项都会跑完再汇总，便于一次看到所有红项；
#   - test 使用 -count=1，避免命中缓存后把「没真跑」当成绿；
#   - 内存优先：本机整包测试曾因 OOM 被系统杀掉，故默认 GOGC=50、
#     GOMEMLIMIT=4GiB，并用 -p 1 串行跑包；宁可慢，不要打崩机器；
#   - 服务包较慢，整轮通常需要数分钟；任何一项失败，脚本以非 0 退出。
set -uo pipefail

cd "$(dirname "$0")/.." || exit 2

export GOGC="${GOGC:-50}"
export GOMEMLIMIT="${GOMEMLIMIT:-4GiB}"

overall=0
run_stage() {
    local name="$1"
    shift
    echo "==> ${name}: $*"
    local start=$SECONDS
    if "$@"; then
        echo "<== ${name}: PASS ($((SECONDS - start))s)"
    else
        local code=$?
        echo "<== ${name}: FAIL (exit ${code}, $((SECONDS - start))s)"
        overall=1
    fi
}

run_stage build go build -p 1 ./...
run_stage vet env GOFLAGS=-p=1 go vet ./...
# internal/service 全量约 9–10 分钟，默认 10m 超时几乎没有余量；显式放宽到 30m，
# 避免把「跑得慢」误报成「测试失败」。
run_stage test go test -p 1 -count=1 -timeout 30m ./...

if [ "${overall}" -ne 0 ]; then
    echo "ACCEPTANCE: FAILED — 整仓 build/vet/test 未全过；单包通过不算全绿。"
    exit 1
fi

echo "ACCEPTANCE: PASSED — 整仓 build/vet/test 全过。"
