package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jeremydwelch/hack-for-hire/internal/content"
	"github.com/jeremydwelch/hack-for-hire/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "hack-for-hire:", err)
		os.Exit(1)
	}
}

func run() error {
	openAll := flag.Bool("all", false, "open every contract, ignoring the unlock order")
	flag.Parse()
	base, err := content.LoadBase()
	if err != nil {
		return err
	}
	contracts, err := content.LoadContracts()
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(ui.New(base, contracts, *openAll), tea.WithAltScreen()).Run()
	return err
}
