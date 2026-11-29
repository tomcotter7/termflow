package storage

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	dataDir = ".termflow"
	planDir = "plans"
	fileExt = ".json"
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "inprogress"
	StatusInReview   Status = "in-review"
	StatusDone       Status = "done"
)

type Task struct {
	ID             string `json:"id,omitempty"`
	Status         Status `json:"status"`
	Subproject     string `json:"subproject,omitempty"`
	Desc           string `json:"desc"`
	FullDesc       string `json:"fulldesc"`
	Created        string `json:"created"`
	Due            string `json:"due"`
	Blocked        bool   `json:"blocked"`
	IgnoreFromPlan bool   `json:"ignorefromplan"`
	Priority       int    `json:"priority"`
	Result         string `json:"result"`
}

type Note struct {
	ID      string `json:"id,omitempty"`
	Created string `json:"created"`
	Content string `json:"content"`
}

type Handler struct {
	dataFolder string
}

func New() (*Handler, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dataFolder := filepath.Join(home, dataDir)
	if err := os.MkdirAll(dataFolder, 0o755); err != nil {
		return nil, err
	}

	planFolder := filepath.Join(dataFolder, planDir)
	if err := os.MkdirAll(planFolder, 0o755); err != nil {
		return nil, err
	}

	return &Handler{
		dataFolder: dataFolder,
	}, nil
}

func loadJSON[T any](h *Handler, file string) (map[string]T, error) {
	path := h.GetPath(file)
	data := make(map[string]T)

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return data, nil
		} else {
			return nil, err
		}
	}

	defer f.Close()
	if err := json.NewDecoder(f).Decode(&data); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return data, nil
}

func saveJSON[T any](h *Handler, file string, data map[string]T) error {
	path := h.GetPath(file)

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "    ")
	if err := enc.Encode(data); err != nil {
		return err
	}

	return nil
}

func (h *Handler) LoadTasks(file string) (map[string]Task, error) {
	data, err := loadJSON[Task](h, file)
	if err != nil {
		return nil, err
	}

	finalData := make(map[string]Task, len(data))
	for id, taskValue := range data {
		taskValue.ID = id         // Set the ID field on the copy
		finalData[id] = taskValue // Store the task with its ID populated
	}
	return finalData, nil
}

func (h *Handler) LoadNotes(file string) (map[string]Note, error) {
	data, err := loadJSON[Note](h, file)
	if err != nil {
		return nil, err
	}

	finalData := make(map[string]Note, len(data))
	for id, noteValue := range data {
		noteValue.ID = id         // Set the ID field on the copy
		finalData[id] = noteValue // Store the task with its ID populated
	}
	return finalData, nil
}

func (h *Handler) SaveTasks(file string, tasks map[string]Task) error {
	return saveJSON[Task](h, file, tasks)
}

func (h *Handler) SaveNotes(file string, notes map[string]Note) error {
	return saveJSON[Note](h, file, notes)
}

const settingsSuffix = "_settings"

type Settings struct {
	HighlightedSubproject string `json:"highlightedSubproject,omitempty"`
}

func (h *Handler) LoadSettings(project string) (Settings, error) {
	var s Settings
	data, err := os.ReadFile(h.GetPath(project + settingsSuffix))
	if os.IsNotExist(err) || (err == nil && len(data) == 0) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func (h *Handler) SaveSettings(project string, s Settings) error {
	data, err := json.MarshalIndent(s, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(h.GetPath(project+settingsSuffix), data, 0o644)
}

func (h *Handler) SavePlanFile(file string, content string) error {
	path := filepath.Join(h.dataFolder, planDir, file)
	return os.WriteFile(path, []byte(content), 0o644)
}

func (h Handler) ReadPlanFile(file string) ([]byte, error) {
	path := filepath.Join(h.dataFolder, planDir, file)
	return os.ReadFile(path)
}

func (h *Handler) SaveBragFile(content string) error {
	year := time.Now().Format("2006")
	filename := "brag" + year + ".md"
	path := filepath.Join(h.dataFolder, filename)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString("\n" + content + "\n")
	return err
}

func (h *Handler) ListAllProjects() ([]string, error) {
	files, err := os.ReadDir(h.dataFolder)
	if err != nil {
		return nil, err
	}

	var filenames []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), fileExt) && strings.Contains(file.Name(), "_notes") == false && !strings.Contains(file.Name(), settingsSuffix) {
			filenames = append(filenames, strings.TrimSuffix(file.Name(), fileExt))
		}
	}

	return filenames, nil
}

func (h *Handler) GetPath(file string) string {
	if !strings.HasSuffix(file, fileExt) {
		file = file + fileExt
	}
	return filepath.Join(h.dataFolder, file)
}

func (h *Handler) GetCurrent() string {
	path := filepath.Join(h.dataFolder, ".current")
	file, err := os.ReadFile(path)
	if err != nil {
		return "default"
	}

	return string(file)
}

func (h *Handler) SaveCurrent(current string) error {
	path := filepath.Join(h.dataFolder, ".current")
	return os.WriteFile(path, []byte(current), 0o644)
}
