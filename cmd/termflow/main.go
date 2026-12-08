package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tomcotter7/termflow/internal/storage"
	"github.com/tomcotter7/termflow/internal/ui"
)

func runHelp() {
	fmt.Println("Hello, World")
}

const addUsage = `Usage: termflow add [flags] "<desc>"

Add a task to the To Do column of the current project.
Flags must come before the description.

Flags:
  -due string
        YYYY-MM-DD, today, tomorrow, mon..fri, end-of-week,
        end-of-month or none. (default "today")
  -p, -priority string
        1 (highest) to 4 (lowest). (default "4")
  -sub, -subproject string
        Subproject name. (default none)
  -h, -help
        Show this help.

Examples:
  termflow add "fix bug"
  termflow add -due fri -p 1 -sub api "fix bug"
`

func runAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprint(fs.Output(), addUsage) }

	var due, priority, subproject string
	fs.StringVar(&due, "due", "today", "")
	fs.StringVar(&priority, "p", "4", "")
	fs.StringVar(&priority, "priority", "4", "")
	fs.StringVar(&subproject, "sub", "", "")
	fs.StringVar(&subproject, "subproject", "", "")
	fs.Parse(args)

	if fs.NArg() != 1 || strings.TrimSpace(fs.Arg(0)) == "" {
		fs.Usage()
		return fmt.Errorf("expected one description, got %d arguments: %q (quote the description, and put flags before it)", fs.NArg(), fs.Args())
	}

	taskInput := storage.TaskInput{
		Desc:       fs.Arg(0),
		Due:        due,
		Priority:   priority,
		Subproject: subproject,
	}
	task, err := storage.CreateTask(taskInput, storage.Task{}, storage.StatusTodo)
	switch {
	case errors.Is(err, storage.ErrInvalidDueDate):
		return fmt.Errorf("invalid due date %q: use YYYY-MM-DD, today, tomorrow, mon..fri, end-of-week, end-of-month or none", due)
	case errors.Is(err, storage.ErrInvalidPriority):
		return fmt.Errorf("invalid priority %q: use 1 to 4", priority)
	case err != nil:
		return fmt.Errorf("create task: %w", err)
	}

	handler, err := storage.New()
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	file := handler.GetCurrent() + ".json"
	tasks, err := handler.LoadTasks(file)
	if err != nil {
		return fmt.Errorf("load tasks: %w", err)
	}
	tasks[task.ID] = task
	if err := handler.SaveTasks(file, tasks); err != nil {
		return fmt.Errorf("save task: %w", err)
	}
	return nil
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "help":
			runHelp()
			return
		case "add":
			if err := runAdd(os.Args[2:]); err != nil {
				fmt.Fprintf(os.Stderr, "termflow add: %v\n", err)
				os.Exit(1)
			}
			return

		}
	}
	p := tea.NewProgram(ui.NewModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
