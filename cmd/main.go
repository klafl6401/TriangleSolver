package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/klafl6401/TriangleSolver/internal/model"
)

func main() {

	fmt.Println(` Reference Triangle:
    A
 c / \ b
  /   \
 B-----C
    a`)

	model := model.InitTriModel()
	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		fmt.Printf("There's been an error: %v", err)
		os.Exit(1)
	}
}
