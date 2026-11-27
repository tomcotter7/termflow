package ui

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tomcotter7/termflow/internal/storage"
)

var (
	ErrInvalidDueDate     = errors.New("invalid due date")
	ErrInvalidPriority    = errors.New("invalid priority")
	ErrFailedToGenerateID = errors.New("failed to generate ID")
)

func randomId() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func (m model) editModeView() string {
	content := m.createTaskForm.inputs.buildFormView()
	return m.centeredView(content)
}

func get_date_diff(dow time.Weekday) string {
	today := time.Now().Weekday()
	diff := int(dow - today)
	if diff <= 0 {
		diff += 7
	}
	dd := time.Now().Add(time.Hour * 24 * time.Duration(diff)).Format("2006-01-02")
	return dd
}

func get_true_datetime(datestring string) (string, error) {
	var dd string
	switch datestring {
	case "today":
		dd = time.Now().Format("2006-01-02")
	case "tomorrow":
		dd = time.Now().Add(24 * time.Hour).Format("2006-01-02")
	case "monday", "mon":
		dd = get_date_diff(time.Monday)
	case "tuesday", "tues":
		dd = get_date_diff(time.Tuesday)
	case "wednesday", "wed":
		dd = get_date_diff(time.Wednesday)
	case "thursday", "thurs":
		dd = get_date_diff(time.Thursday)
	case "end-of-week", "friday", "fri":
		dd = get_date_diff(time.Friday)
	case "end-of-month":
		now := time.Now()
		firstOfNextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
		lastOfThisMonth := firstOfNextMonth.Add(-time.Hour * 24)
		dd = lastOfThisMonth.Format("2006-01-02")
	case "none":
		dd = "none"
	case "":
		dd = time.Now().Format("2006-01-02")
	default:
		date, err := time.Parse("2006-01-02", datestring)
		if err != nil {
			return "", err
		}
		dd = date.Format("2006-01-02")
	}
	return dd, nil
}

type TaskInput struct {
	Subproject string
	Desc       string
	FullDesc   string
	Due        string
	Priority   string
	Result     string
}

func CreateTask(in TaskInput, existing storage.Task, status storage.Status) (storage.Task, error) {
	dd, err := get_true_datetime(in.Due)
	if err != nil {
		return storage.Task{}, ErrInvalidDueDate
	}
	if in.Priority == "" {
		in.Priority = "4" // lowest priority, matches the clamp on "-"
	}
	priority, err := strconv.Atoi(in.Priority)
	if err != nil || priority < 1 || priority > 4 {
		return storage.Task{}, ErrInvalidPriority
	}

	isNewTask := existing.ID == ""
	if isNewTask {
		id, err := randomId()
		if err != nil {
			return storage.Task{}, fmt.Errorf("%w: %w", ErrFailedToGenerateID, err)
		}
		existing.ID = id
		existing.Created = time.Now().Format("2006-01-02")
		existing.Blocked = false
	}

	newTask := storage.Task{
		ID:             existing.ID,
		Status:         status,
		Subproject:     in.Subproject,
		Desc:           in.Desc,
		FullDesc:       in.FullDesc,
		Created:        existing.Created,
		Due:            dd,
		Blocked:        existing.Blocked,
		IgnoreFromPlan: existing.IgnoreFromPlan,
		Priority:       priority,
		Result:         in.Result,
	}

	return newTask, nil
}

func (m *model) submitTaskForm() {
	in := TaskInput{
		Subproject: m.createTaskForm.inputs.ti[0].Value(),
		Desc:       m.createTaskForm.inputs.ti[1].Value(),
		Due:        m.createTaskForm.inputs.ti[2].Value(),
		Priority:   m.createTaskForm.inputs.ti[3].Value(),
		FullDesc:   m.createTaskForm.inputs.ta[0].Value(),
		Result:     m.createTaskForm.inputs.ta[1].Value(),
	}
	existing := m.tasks[m.createTaskForm.inputTaskId]

	task, err := CreateTask(in, existing, columnNames[m.cursor.col])
	switch {
	case errors.Is(err, ErrInvalidDueDate):
		m.createTaskForm.inputs.focusInput(2)
		return
	case errors.Is(err, ErrInvalidPriority):
		m.createTaskForm.inputs.focusInput(3)
		return
	case err != nil:
		m.err = err
		m.mode = ErrorMode
		return
	}

	m.tasks[task.ID] = task
	m.saveAndUpdateTasks()
	m.mode = NormalMode
	m.createTaskForm.inputs.reset()
	m.createTaskForm.inputTaskId = ""
}

func (m model) handleEditModelUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
		m.createTaskForm.inputs.updateTextAreas(m.termWidth, m.termHeight)
	case tea.KeyMsg:

		if msg.String() == "enter" && m.createTaskForm.inputs.onSubmitButton() {
			m.submitTaskForm()
			return m, nil
		}

		switch k := msg.String(); k {
		case "esc":
			m.mode = m.prevMode
			m.createTaskForm.inputs.reset()
			m.createTaskForm.inputTaskId = ""
			return m, nil
		case "tab":
			m.createTaskForm.inputs.increaseFocusedIndex()
			return m, nil
		case "shift+tab":
			m.createTaskForm.inputs.decreaseFocusedIndex()
			return m, nil
		case "ctrl+s":
			// NOTE: If we upgrade to bubbletea v2, we can use "shift+enter" instead of ctrl+s, which is more intuitive for submitting a form.
			m.submitTaskForm()
			return m, nil
		}
	}

	cmd := m.createTaskForm.inputs.updateInputs(msg)
	return m, cmd
}
