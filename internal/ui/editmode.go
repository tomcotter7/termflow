package ui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tomcotter7/termflow/internal/storage"
)

func (m model) editModeView() string {
	content := m.createTaskForm.inputs.buildFormView()
	return m.centeredView(content)
}

func (m *model) submitTaskForm() {
	in := storage.TaskInput{
		Subproject: m.createTaskForm.inputs.ti[0].Value(),
		Desc:       m.createTaskForm.inputs.ti[1].Value(),
		Due:        m.createTaskForm.inputs.ti[2].Value(),
		Priority:   m.createTaskForm.inputs.ti[3].Value(),
		FullDesc:   m.createTaskForm.inputs.ta[0].Value(),
		Result:     m.createTaskForm.inputs.ta[1].Value(),
	}
	existing := m.tasks[m.createTaskForm.inputTaskId]

	task, err := storage.CreateTask(in, existing, columnNames[m.cursor.col])
	switch {
	case errors.Is(err, storage.ErrInvalidDueDate):
		m.createTaskForm.inputs.focusInput(2)
		return
	case errors.Is(err, storage.ErrInvalidPriority):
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
