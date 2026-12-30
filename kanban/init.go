// Package kanban 打印版本信息
package kanban

import (
	"fmt"
	"os"

	"github.com/FloatTech/zbputils/control"
	"github.com/fumiama/go-registry"

	"github.com/FloatTech/ZeroBot-Plugin/kanban/banner"
)

//go:generate go run github.com/FloatTech/ZeroBot-Plugin/kanban/gen

var reg registry.Storage

func init() {
	data, err := os.ReadFile(control.Md5File)
	if err == nil {
		reg, _ = registry.NewStorage(data)
	}
	PrintBanner()
}

// PrintBanner ...
func PrintBanner() {
	fmt.Print(
		"\n======================[ZeroBot-Plugin]======================",
		"\n", banner.Banner, "\n",
		"----------------------[ZeroBot-公告栏]----------------------",
		"\n", Kanban(), "\n",
		"============================================================\n\n",
	)
}

// Kanban ...
func Kanban() string {
	if reg.Md5 == [16]byte{} {
		return ""
	}
	text, err := reg.Get("ZeroBot-Plugin/kanban")
	if err != nil {
		return err.Error()
	}
	return text
}
