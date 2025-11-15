package clickup

import (
	"fmt"
	"strconv"
	"time"
)

// CUTimestamp represents a ClickUp timestamp.
type CUTimestamp time.Time

func (t *CUTimestamp) UnmarshalJSON(rawTime []byte) error {

	str := string(rawTime)
	if str == "null" {
		z := CUTimestamp(time.Time{})
		*t = z
		return nil
	}
	str = str[1 : len(str)-1] // trim quote characters
	ts, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		return err
	}

	u := CUTimestamp(time.UnixMilli(ts))
	*t = u

	return nil
}

type Team struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
	Avatar string `json:"avatar"`
}

type Space struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Private bool   `json:"private"`
}

type List struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Status    string      `json:"status"`
	StartDate CUTimestamp `json:"start_date"`
	DueDate   CUTimestamp `json:"due_date"`
}

type Status struct {
	Status     string `json:"status"`
	Color      string `json:"color"`
	Orderindex any    `json:"orderindex"`
	Type       string `json:"type"`
}

type Assignee struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Initials string `json:"initials"`
	Username string `json:"username"`
}

type Task struct {
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Status              Status     `json:"status"`
	MarkdownDescription string     `json:"markdown_description"`
	Assignees           []Assignee `json:"assignees"`
}

type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (f Folder) FilterValue() string {
	return f.ID
}

func (f Folder) Title() string {
	return f.Name
}

func (f Folder) Description() string {
	return fmt.Sprintf("%v (%v)", f.Name, f.ID)
}
