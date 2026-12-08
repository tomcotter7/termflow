package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) switchProjectModeView() string {
	return listContainerStyle.Render(m.projects.View())
}

func (m model) handleSwitchProjectModeUpdates(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q", "esc":
			m.mode = CommandMode
			return m, nil
		case "enter":
			if m.projects.SelectedItem().(item).Title() == m.activeProject {
				return m, nil
			}
			m.activeProject = m.projects.SelectedItem().(item).Title()
			m.handler.SaveCurrent(m.activeProject)
			sts, err := m.handler.LoadTasks(m.activeProject + ".json")
			if err != nil {
				m.err = err
				m.mode = ErrorMode
				return m, nil
			}
			m.tasks = sts
			settings, err := m.handler.LoadSettings(m.activeProject)
			if err != nil {
				m.err = err
				m.mode = ErrorMode
				return m, nil
			}
			notes, err := m.handler.LoadNotes(m.activeProject + "_notes.json")
			if err != nil {
				m.err = err
				m.mode = ErrorMode
				return m, nil
			}
			m.notes = notes
			m.notesList = createNotesListModel(m.notes)
			m.highlightedSubproject = settings.HighlightedSubproject
			m.formattedTasks = formatTasks(m.tasks, m.highlightedSubproject)
			m.mode = NormalMode
			m.cursor.row = 0
			m.cursor.col = 0
			return m, nil
		}
	case tea.WindowSizeMsg:
		h, v := listContainerStyle.GetFrameSize()
		m.projects.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.projects, cmd = m.projects.Update(msg)
	return m, cmd
}
