package model

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/klafl6401/TriangleSolver/internal/triangle"
)

type TriModel struct {
	curTriangle triangle.Triangle
}

func (m TriModel) Init() tea.Cmd {
	return nil
}

func (m TriModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m TriModel) View() string {
	return m.curTriangle.View()
}

func InitTriModel() TriModel {
	reader := bufio.NewReader(os.Stdin)
	sides := map[byte]float64{}
	angles := map[byte]float64{}

	for _, s := range triangle.ALL_SIDES {
		fmt.Printf("side %s: ", string(s))
		input, err := reader.ReadString('\n')
		if err != nil {
			os.Exit(1)
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		number, err := strconv.ParseFloat(input, 64)
		if err != nil {
			os.Exit(1)
		}

		sides[s] = number
	}

	for _, s := range triangle.ALL_ANGLES {
		fmt.Printf("angle %s: ", string(s))
		input, err := reader.ReadString('\n')
		if err != nil {
			os.Exit(1)
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		number, err := strconv.ParseFloat(input, 64)
		if err != nil {
			os.Exit(1)
		}

		angles[s] = number
	}

	fmt.Print("\x1b[H\x1b[2J")

	newTri := triangle.NewTriangle(
		sides,
		angles,
	)

	suc := newTri.Solve()
	fmt.Printf("Triangle solved: %v", suc)

	m := TriModel{
		curTriangle: newTri,
	}

	return m
}
