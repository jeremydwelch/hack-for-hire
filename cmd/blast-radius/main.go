package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"blast-radius/internal/content"
	"blast-radius/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "blast-radius:", err)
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
