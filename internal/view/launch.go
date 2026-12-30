package view

import "fmt"

const steamAppIDMax = 9_999_999_999

// steamRunURL 把合法 appid 拼成 `steam://rungameid/<id>`（与旧桌面端 lib/launch.ts 同口径）：
// 不 spawn 进程、不执行 shell，只把地址交给系统已注册的 Steam 协议处理器。
// 非法 appid 返回 ("", false)。
func steamRunURL(appid uint64) (string, bool) {
	if appid == 0 || appid > steamAppIDMax {
		return "", false
	}
	return fmt.Sprintf("steam://rungameid/%d", appid), true
}
