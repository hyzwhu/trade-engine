package main

import (
	_ "trade/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"trade/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
