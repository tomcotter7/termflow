package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"
)

var (
	ErrInvalidDueDate     = errors.New("invalid due date")
	ErrInvalidPriority    = errors.New("invalid priority")
	ErrFailedToGenerateID = errors.New("failed to generate ID")
)

func RandomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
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

func CreateTask(in TaskInput, existing Task, status Status) (Task, error) {
	dd, err := get_true_datetime(in.Due)
	if err != nil {
		return Task{}, ErrInvalidDueDate
	}
	if in.Priority == "" {
		in.Priority = "4" // lowest priority, matches the clamp on "-"
	}
	priority, err := strconv.Atoi(in.Priority)
	if err != nil || priority < 1 || priority > 4 {
		return Task{}, ErrInvalidPriority
	}

	isNewTask := existing.ID == ""
	if isNewTask {
		id, err := RandomID()
		if err != nil {
			return Task{}, fmt.Errorf("%w: %w", ErrFailedToGenerateID, err)
		}
		existing.ID = id
		existing.Created = time.Now().Format("2006-01-02")
		existing.Blocked = false
	}

	newTask := Task{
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
