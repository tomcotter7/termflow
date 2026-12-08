package ui

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tomcotter7/termflow/internal/storage"
)

type editorClosedMsg struct {
	content string
	err     error
}

func editorFailed(err error) tea.Cmd {
	return func() tea.Msg { return editorClosedMsg{err: err} }
}

func openNoteEditor(previousNote string) tea.Cmd {
	f, err := os.CreateTemp("", "termflow-note-*.md")
	if err != nil {
		return editorFailed(err)
	}
	_, err = f.WriteString(previousNote)
	f.Close()
	if err != nil {
		os.Remove(f.Name())
		return editorFailed(err)
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim"
	}
	return tea.ExecProcess(exec.Command(editor, f.Name()), func(err error) tea.Msg {
		defer os.Remove(f.Name())
		if err != nil {
			return editorClosedMsg{err: err, content: ""}
		}
		content, err := os.ReadFile(f.Name())
		if err != nil {
			return editorClosedMsg{err: err, content: ""}
		}
		return editorClosedMsg{err: nil, content: strings.TrimSpace(string(content))}
	})
}

func (m *model) saveNote(note string) {
	id := m.addNoteForm.prevID
	var created string

	if id != "" {
		created = m.notes[id].Created
	} else {
		var err error
		id, err = storage.RandomID()
		if err != nil {
			m.err = err
			m.mode = ErrorMode
			return
		}
		created = time.Now().Format("2006-01-02")
	}
	newNote := storage.Note{
		ID:      id,
		Created: created,
		Content: note,
	}
	updated := maps.Clone(m.notes)
	updated[id] = newNote
	if err := m.handler.SaveNotes(m.activeProject+"_notes.json", updated); err != nil {
		m.err = err
		m.mode = ErrorMode
		return
	}
	m.notes = updated
	m.notesList = createNotesListModel(m.notes)
	m.resizeNotesView()
	m.syncNotePreview()
	m.mode = m.prevMode
	m.addNoteForm.inputs.reset()
	m.addNoteForm.prevID = ""
	return
}

func (m model) handleAddNoteModeUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorClosedMsg:
		if msg.err != nil {
			m.err = fmt.Errorf("editor: %w", msg.err)
			m.mode = ErrorMode
			return m, nil
		}
		// An empty file means the user cancelled (e.g. :q! on a new note): save nothing.
		if strings.TrimSpace(msg.content) == "" {
			m.mode = m.prevMode
			m.addNoteForm.prevID = ""
			return m, nil
		}
		m.saveNote(msg.content)
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.mode = m.prevMode
		}
	}

	return m, nil
}
