package main

import (
	"fmt"
	"github.com/charmbracelet/bubbles/key"
	"github.com/fzdwx/infinite"
	"github.com/fzdwx/infinite/components/selection/singleselect"
	"os"
	"os/exec"
	"os/user"
	"path"
	"strings"
)

func loadServers() []string {
	u, err := user.Current()
	if err != nil {
		panic(err)
	}
	s := make([]string, 0)
	buf, err := os.ReadFile(path.Join(u.HomeDir, ".ssh", "config"))
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(buf), "\n") {
		if strings.HasPrefix(line, "Host ") && !strings.Contains(line, "*") {
			s = append(s, strings.TrimPrefix(line, "Host "))
		}
	}
	return s
}

func main() {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println(err)
		}
	}()

	servers := loadServers()
	selectKeymap := singleselect.DefaultSingleKeyMap()
	selectKeymap.Confirm = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm selection"),
	)
	selectKeymap.Choice = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "finish select"),
	)
	selectedIndex, err := infinite.NewSingleSelect(
		servers,
		singleselect.WithDefaultFiltering(),
		singleselect.WithKeyBinding(selectKeymap),
		singleselect.WithPageSize(10),
	).Display("ssh")
	if err != nil {
		fmt.Println(err)
		return
	}
	cmd := exec.Command("ssh", servers[selectedIndex])
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Println(err)
		return
	}
}
