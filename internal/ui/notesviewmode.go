package ui

import (
	"maps"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var notesPreviewStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Margin(1, 1)

func (m model) notesViewModeView() string {
	list := listContainerStyle.Render(m.notesList.View())
	preview := notesPreviewStyle.Render(m.notesPreview.View())
	return lipgloss.JoinHorizontal(lipgloss.Top, list, preview)
}

func (m *model) resizeNotesView() {
	half := m.termWidth / 2
	lh, lv := listContainerStyle.GetFrameSize()
	m.notesList.SetSize(half-lh, m.termHeight-lv)
	ph, pv := notesPreviewStyle.GetFrameSize()
	m.notesPreview.Width = half - ph
	m.notesPreview.Height = m.termHeight - pv
}

func (m *model) syncNotePreview() {
	selectedNote := m.notesList.SelectedItem()
	if selectedNote == nil {
		asciiCharacter := `
           z
         z
   /\_/\
  ( -.- )
  (> ♡ <)~

no notes, just naps`
		cat := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF87D7")).Render(asciiCharacter)
		m.notesPreview.SetContent(lipgloss.Place(m.notesPreview.Width, m.notesPreview.Height, lipgloss.Center, lipgloss.Center, cat))
		return
	}
	text := selectedNote.(item).desc
	text = lipgloss.NewStyle().Width(m.notesPreview.Width).Render(text)
	m.notesPreview.SetContent(text)
}

func (m model) handleNotesViewModeUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
		m.resizeNotesView()
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q", "esc":
			state := m.notesList.FilterState()
			// esc on an applied filter clears it: let the list have the key.
			if state == list.Unfiltered || (state == list.FilterApplied && msg.String() == "q") {
				m.mode = CommandMode
				return m, nil
			}
		case "d":
			state := m.notesList.FilterState()
			if state == list.Filtering {
				break
			}
			selected, ok := m.notesList.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			index := m.notesList.Index()
			remaining := maps.Clone(m.notes)
			delete(remaining, selected.id)
			if err := m.handler.SaveNotes(m.activeProject+"_notes.json", remaining); err != nil {
				m.err = err
				m.mode = ErrorMode
				return m, nil
			}
			m.notes = remaining
			m.notesList = createNotesListModel(m.notes)
			m.resizeNotesView()

			if state == list.Unfiltered {
				m.notesList.Select(max(0, min(index, len(m.notesList.Items())-1)))
			}
			m.syncNotePreview()
			return m, nil
		case "e":
			if m.notesList.FilterState() == list.Filtering {
				break
			}
			selected, ok := m.notesList.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			desc := selected.desc

			m.addNoteForm.inputs.ta[0].SetValue(desc)
			m.addNoteForm.prevID = selected.id
			m.prevMode = NotesViewMode
			m.mode = AddNoteMode // so handleAddNoteModeUpdate gets the editorClosedMsg
			return m, openNoteEditor(desc)

		case "enter":
			if m.notesList.FilterState() != list.Filtering {
				selected, ok := m.notesList.SelectedItem().(item)
				if !ok {
					return m, nil
				}
				desc := selected.desc
				m.prevMode = NotesViewMode
				m.mode = EditMode
				m.createTaskForm.inputs.focusInput(0)
				m.createTaskForm.inputs.ta[0].SetValue(desc)
				m.createTaskForm.inputTaskId = ""
				m.createTaskForm.inputs.ta[0].SetWidth(m.termWidth / 2)
				m.createTaskForm.inputs.ta[0].SetHeight(m.termHeight / 4)
				m.createTaskForm.inputs.ta[1].SetWidth(m.termWidth / 2)
				m.createTaskForm.inputs.ta[1].SetHeight(m.termHeight / 4)

				// NOTE; we do not delete the note here, user has to manually delete it.

				return m, nil
			}
		}

	}

	var cmd tea.Cmd
	m.notesList, cmd = m.notesList.Update(msg)
	m.syncNotePreview()
	return m, cmd
}
