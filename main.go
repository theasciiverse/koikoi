package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/ngs/gocui"
)

func main() {
	var configDir, langFlag string
	flag.StringVar(&configDir, "config", "", trf("設定ディレクトリのパス (デフォルト: %s)", DefaultBaseDir()))
	flag.StringVar(&langFlag, "lang", "", tr("表示言語 (en, ja)。次回も有効"))
	flag.Parse()
	if langFlag != "" && !validLang(langFlag) {
		fmt.Fprintf(os.Stderr, tr("エラー: %v\n"), tr("言語は en か ja です"))
		os.Exit(2)
	}

	if configDir == "" {
		configDir = DefaultBaseDir()
	}

	ui := NewUI()
	ui.langFlag = langFlag
	ui.Init(configDir)

	if err := ui.Run(); err != nil && !errors.Is(err, gocui.ErrQuit) {
		session.Error("stopped", "error", err)
		fmt.Fprintf(os.Stderr, tr("エラー: %v\n"), err)
		os.Exit(1)
	}
	session.Info("quit")
}
