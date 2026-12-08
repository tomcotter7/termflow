package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tomcotter7/termflow/internal/storage"
)

func transposeTasks(l [4][]storage.Task) [][4]storage.Task {
	max_len := 0
	for _, col := range l {
		max_len = max(max_len, len(col))
	}
	l_t := make([][4]storage.Task, max_len)
	for i := range max_len {
		l_t[i] = [4]storage.Task{}
		for j := range 4 {
			if i < len(l[j]) {
				l_t[i][j] = l[j][i]
			}
		}
	}

	return l_t
}

func addPadding(ipt string, space int, title bool) string {
	diff := space - len(ipt)

	if diff <= 0 {
		newS := " " + ipt[:(space-4)] + "..."
		return newS
	}

	if title {
		lpadding := (diff / 2)
		rpadding := max(space-len(ipt)-lpadding, 0)
		return strings.Repeat(" ", lpadding) + ipt + strings.Repeat(" ", rpadding)
	}

	return " " + ipt + strings.Repeat(" ", (diff-1))
}

func getLongestTaskLength(tasks map[string]storage.Task) int {
	maxLength := 0
	for _, v := range tasks {
		maxLength = max(maxLength, len(v.Subproject+": "+v.Desc))
	}

	return maxLength
}

func (m *model) centeredView(content string) string {
	contentHeight := strings.Count(content, "\n") + 1
	topPadding := (m.termHeight - contentHeight) / 8
	style := lipgloss.NewStyle().Width(m.termWidth).Align(lipgloss.Center).PaddingTop(topPadding)
	return style.Render(content)
}

func (m *model) switchToEditMode(task storage.Task, focusIdx int) {
	m.prevMode = NormalMode
	m.mode = EditMode
	m.createTaskForm.PopulateFromTask(task)
	m.createTaskForm.inputs.focusInput(focusIdx)
	m.createTaskForm.inputs.updateTextAreas(m.termWidth, m.termHeight)
}

func (m *model) saveAndUpdateTasks(tasks ...storage.Task) {
	for _, t := range tasks {
		m.tasks[t.ID] = t
	}
	m.formattedTasks = formatTasks(m.tasks, m.highlightedSubproject)
	filename := m.activeProject + ".json"
	m.handler.SaveTasks(filename, m.tasks)
}

func (m *model) selectedTask() (storage.Task, bool) {
	if len(m.formattedTasks[m.cursor.col]) <= m.cursor.row {
		return storage.Task{}, false
	}
	item := m.formattedTasks[m.cursor.col][m.cursor.row]
	task, exist := m.tasks[item.ID]
	return task, exist
}

func (m model) handleNormalModelUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "l", "right":
			m.cursor.IncCol(m.formattedTasks)
		case "h", "left":
			m.cursor.DecCol(m.formattedTasks)
		case "j", "down":
			m.cursor.IncRow(len(m.formattedTasks[m.cursor.col]) - 1)
		case "k", "up":
			m.cursor.DecRow()
		case "0":
			m.cursor.MoveToFirstCol(m.formattedTasks)
		case "$":
			m.cursor.MoveToLastCol(m.formattedTasks)
		case "G":
			m.cursor.MoveToLastRow(len(m.formattedTasks[m.cursor.col]) - 1)
		case "g":
			if m.lastKey == "g" {
				m.cursor.MoveToFirstRow()
				m.lastKey = ""
			} else {
				m.lastKey = "g"
			}
			return m, nil
		case "p":
			if task, exists := m.selectedTask(); exists && m.cursor.col < len(columnNames)-1 {
				task.Status = columnNames[m.cursor.col+1]
				m.saveAndUpdateTasks(task)
				m.cursor.IncCol(m.formattedTasks)
				if m.cursor.col == len(columnNames)-1 {
					m.createTaskForm.inputs.taHidden[1] = false
					m.switchToEditMode(task, 4)
				}
			}

		case "r":
			if task, exists := m.selectedTask(); exists && m.cursor.col > 0 {
				task.Status = columnNames[m.cursor.col-1]
				m.saveAndUpdateTasks(task)
				m.cursor.DecCol(m.formattedTasks)
			}
		case "b":
			if task, exists := m.selectedTask(); exists {
				task.Blocked = !task.Blocked
				m.saveAndUpdateTasks(task)
			}

		case "a":
			m.mode = EditMode
			m.createTaskForm.inputs.focusInput(0)
			m.createTaskForm.inputTaskId = ""
			m.createTaskForm.inputs.updateTextAreas(m.termWidth, m.termHeight)
			m.createTaskForm.inputs.taHidden[1] = true
		case "e":
			if task, exists := m.selectedTask(); exists {
				m.createTaskForm.inputs.taHidden[1] = true
				m.switchToEditMode(task, 0)
			}
		case "t":
			if task, exists := m.selectedTask(); exists {

				today := time.Now().Format("2006-01-02")

				if task.Due != today {
					task.Due = today
				} else {
					task.Due = "none"
				}
				m.saveAndUpdateTasks(task)
			}
		case "d":
			if task, exists := m.selectedTask(); exists {
				delete(m.tasks, task.ID)
				m.saveAndUpdateTasks()
			}
		case "i":
			if task, exists := m.selectedTask(); exists {
				task.IgnoreFromPlan = !task.IgnoreFromPlan
				m.saveAndUpdateTasks(task)
			}
		case "+":
			if task, exists := m.selectedTask(); exists {
				task.Priority = max(1, task.Priority-1)
				m.saveAndUpdateTasks(task)
			}
		case "-":
			if task, exists := m.selectedTask(); exists {
				task.Priority = min(4, task.Priority+1)
				m.saveAndUpdateTasks(task)
			}
		case "n":
			m.prevMode = NormalMode
			m.mode = AddNoteMode
			return m, openNoteEditor("")
		case "^":
			if task, exists := m.selectedTask(); exists {
				subproject := task.Subproject
				if subproject == "" {
					return m, nil
				}
				if subproject == m.highlightedSubproject {
					subproject = ""
				}
				m.highlightedSubproject = subproject
				if err := m.handler.SaveSettings(m.activeProject, storage.Settings{HighlightedSubproject: subproject}); err != nil {
					m.err = err
					m.mode = ErrorMode
					return m, nil
				}
				m.formattedTasks = formatTasks(m.tasks, m.highlightedSubproject)
				m.cursor.row = 0
			}
			return m, nil
		case "?":
			m.showHelp = !m.showHelp
		case ":":
			m.mode = CommandMode
			m.commands.SetSize(m.termWidth-2, m.termHeight-2)
		}
	}

	return m, nil
}

func (m model) renderTaskString(task storage.Task, i int, j int, space int, numColumns int) string {
	taskString := task.Desc
	if task.Subproject != "" {
		taskString = task.Subproject + ": " + taskString
	}

	if task.Priority == 1 {
		taskString = "! " + taskString
	}

	if m.cursor.row == i && m.cursor.col == j {
		if len(taskString) > 0 {
			taskString = "> " + taskString
		} else {
			taskString = "--+--"
		}
	}

	taskString = addPadding(taskString, space, false)

	if task.Status == storage.StatusDone {
		if task.IgnoreFromPlan {
			return excludedDoneStyle.Render(taskString)
		} else {
			return doneStyle.Render(taskString)
		}
	}

	if task.Due == "none" {
		if task.Blocked {
			return redBackground.Render(taskString)
		}
		return taskString

	}

	addRedBackground := false
	if task.Blocked {
		addRedBackground = true
	}

	due, err := time.ParseInLocation("2006-01-02", task.Due, time.Local)
	if err != nil {
		if addRedBackground {
			return redBackground.Render(taskString)
		}
		return taskString
	}

	y, mo, d := time.Now().Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, time.Local)

	var style lipgloss.Style
	switch {
	case due.Before(today):
		style = lateStyle
	case due.Equal(today):
		style = dueTodayStyle
	case due.Before(today.AddDate(0, 0, 4)):
		style = dueIn3DaysStyle
	case due.Before(today.AddDate(0, 0, 6)):
		style = dueIn5DaysStyle
	default:
		if addRedBackground {
			return redBackground.Render(taskString)
		}
		return taskString
	}

	if addRedBackground {
		style = style.Background(lipgloss.Color("#B33B3B"))
	}
	return style.Render(taskString)
}

func (m model) renderTasks(s *strings.Builder, space int, numColumns int) {
	tt := transposeTasks(m.formattedTasks)
	for i := range tt {
		tasks := make([]string, numColumns)
		for j := range numColumns {
			taskData := tt[i][j]
			tasks[j] = m.renderTaskString(taskData, i, j, space, numColumns)
		}

		formatStr := "║" + strings.Repeat("%s║", numColumns) + "\n"
		args := make([]interface{}, numColumns)
		for j := range numColumns {
			args[j] = tasks[j]
		}
		s.WriteString(fmt.Sprintf(formatStr, args...))
	}
}

func (m model) normalModeView() string {
	numColumns := len(columnNames)
	ll := getLongestTaskLength(m.tasks)

	tTitle := fmt.Sprintf("%s (%d)", storage.StatusTodo, len(m.formattedTasks[0]))
	iTitle := fmt.Sprintf("%s (%d)", storage.StatusInProgress, len(m.formattedTasks[1]))
	rTitle := fmt.Sprintf("%s (%d)", storage.StatusInReview, len(m.formattedTasks[2]))
	dTitle := fmt.Sprintf("%s (%d)", storage.StatusDone, len(m.formattedTasks[3]))

	maxTaskLength := (m.termWidth - 8) / numColumns

	minPadding := m.termWidth / 10
	space := max(ll, len(tTitle), len(iTitle), len(rTitle), len(dTitle)) + minPadding

	if maxTaskLength > 0 {
		space = min(space, maxTaskLength)
	}

	switch m.cursor.col {
	case 0:
		tTitle = "* " + tTitle
	case 1:
		iTitle = "* " + iTitle
	case 2:
		rTitle = "* " + rTitle
	case 3:
		dTitle = "* " + dTitle
	}

	tTitle, iTitle, rTitle, dTitle = addPadding(tTitle, space, true), addPadding(iTitle, space, true), addPadding(rTitle, space, true), addPadding(dTitle, space, true)

	tTitle = redText.Render(tTitle)
	iTitle = yellowText.Render(iTitle)
	rTitle = blueText.Render(rTitle)
	dTitle = greenText.Render(dTitle)

	var s strings.Builder

	cells := make([]string, numColumns)
	for i := range cells {
		cells[i] = strings.Repeat("═", space)
	}

	s.WriteString("╔" + strings.Join(cells, "╦") + "╗\n")
	s.WriteString(fmt.Sprintf("║%s║%s║%s║%s║", tTitle, iTitle, rTitle, dTitle) + "\n")
	s.WriteString("╠" + strings.Join(cells, "╬") + "╣\n")

	m.renderTasks(&s, space, numColumns)

	s.WriteString("╠" + strings.Join(cells, "╩") + "╣\n")

	projectPadding := (space * numColumns) + 2 - len(m.activeProject)

	s.WriteString("║" + " " + m.activeProject + strings.Repeat(" ", projectPadding) + "║\n")
	if m.err != nil {
		errorPadding := (space * numColumns) + 2 - len(m.err.Error())
		s.WriteString("║" + " " + redBackground.Render(m.err.Error()) + strings.Repeat(" ", errorPadding) + "║\n")
	}
	wpPadding := (space * numColumns) + 2 - len(m.wp)
	s.WriteString("║" + " " + blueBackground.Render(m.wp) + strings.Repeat(" ", wpPadding) + "║\n")

	s.WriteString("╚" + strings.Repeat("═", (space*numColumns)+3) + "╝\n")

	if m.showHelp {
		s.WriteString(helpStyle.Render("\nCommands:\n"))
		s.WriteString(helpStyle.Render("\na: (a)dd • p: (p)romote • r: (r)egress • d: (d)elete • e: (e)dit • \nt: (t)oday • b: (b)locked • i: (i)gnore from .plan • n: (n)ew note • q: (q)uit • ':': command-mode • ?: hide\n"))
	} else {
		s.WriteString(helpStyle.Render("\n?: help\n"))
	}

	content := s.String()
	return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, content)
}
