package main

import (
	"flag"
	"fmt"
	"os"

	guipkg "github.com/smallnest/upgrade_poker/ui/gui"
)

var Version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "show version")
	autoplay := flag.Bool("autoplay", false, "let the GUI auto-play the human seat")
	autoplayFast := flag.Bool("autoplay-fast", false, "speed up auto-play pauses")
	flowTest := flag.Bool("flow-test", false, "force both teams through every level for GUI flow testing")
	flag.Parse()

	if *showVersion {
		fmt.Printf("upgrade_poker %s\n", Version)
		os.Exit(0)
	}

	gui := guipkg.New()
	gui.SetAutoplay(*autoplay)
	gui.SetAutoplayFast(*autoplayFast)
	game := NewGame(gui)
	game.SetFlowTestMode(*flowTest)

	if err := gui.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "无法初始化界面: %v\n", err)
		os.Exit(1)
	}
	defer gui.Close()

	if err := gui.Run(game.Run); err != nil {
		fmt.Fprintf(os.Stderr, "界面运行失败: %v\n", err)
		os.Exit(1)
	}
}
