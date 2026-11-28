package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	labelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	errStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "ask":
		if len(os.Args) < 3 {
			fmt.Println(errStyle.Render("error: missing question"))
			fmt.Println(`usage: docpilot ask "<question>"`)
			os.Exit(1)
		}
		ask(strings.Join(os.Args[2:], " "))
	default:
		fmt.Println(errStyle.Render("unknown command: " + os.Args[1]))
		usage()
		os.Exit(1)
	}
}

func ask(question string) {
	header := titleStyle.Render("DocPilot")
	body := labelStyle.Render("Question: ") + question + "\n\n" +
		labelStyle.Render("Answer: ") + "(not connected to the Agent Orchestrator yet)"
	fmt.Println(boxStyle.Render(header + "\n" + body))
}

func usage() {
	fmt.Println(titleStyle.Render("DocPilot CLI"))
	fmt.Println("commands:")
	fmt.Println(`  ask "<question>"   ask a question about your uploaded documents`)
}
