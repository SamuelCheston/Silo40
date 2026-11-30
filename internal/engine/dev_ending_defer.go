package engine

import (
	"os"
	"strconv"
)

// devDeferInformationUntilYear 是审计专用开发开关：设置
// SILO40_DEV_DEFER_INFORMATION_UNTIL_YEAR=YYYY 后，在 silo 当前年份到达
// YYYY 之前不结算 INFORMATION《共证》。默认未设置（0）= 关闭，正式玩法
// 与既有测试完全不受影响。仅用于内容可达性审计时“跑到想看的内容为止”。
func devDeferInformationUntilYear() int {
	raw := os.Getenv("SILO40_DEV_DEFER_INFORMATION_UNTIL_YEAR")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// informationEndingDeferred 判断当前年份是否仍处于“延迟《共证》”窗口内。
func informationEndingDeferred(year int) bool {
	until := devDeferInformationUntilYear()
	if until <= 0 {
		return false
	}
	return year < until
}

// devDeferEndingUntilYear 是审计用的更强开关：设置
// SILO40_DEV_DEFER_ENDING_UNTIL_YEAR=YYYY 后，在该年份之前不结算任何结局
// （含 EXCLUSIONIST / PERSONAL_RULE / FRACTURE / INFORMATION），让晚段内容
// 先跑出来。默认 0 = 关闭，正式玩法不受影响。
func devDeferEndingUntilYear() int {
	raw := os.Getenv("SILO40_DEV_DEFER_ENDING_UNTIL_YEAR")
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// allEndingsDeferred 判断当前是否处于“全部结局延迟”窗口内。
func allEndingsDeferred(year int) bool {
	until := devDeferEndingUntilYear()
	if until <= 0 {
		return false
	}
	return year < until
}
