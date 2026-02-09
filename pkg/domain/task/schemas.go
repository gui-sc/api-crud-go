package task

import (
	"encoding/json"
	"time"
)

type Status int

const (
	TODO  Status = 1
	DOING Status = 2
	DONE  Status = 3
)

type Priority int

const (
	LOW    Priority = 1
	MEDIUM Priority = 2
	HIGH   Priority = 3
)

type Task struct {
	ID          int64     `schema:"id" validate:"number"`
	Title       string    `schema:"title" binding:"required"`
	Description string    `schema:"description" validate:"omitempty" json:"description,omitempty"`
	Status      Status    `schema:"status" binding:"required" validate:"number"`
	Priority    Priority  `schema:"priority" binding:"required" validate:"number"`
	DueDate     time.Time `schema:"dueDate" binding:"required"`
	Tags        []string  `schema:"tags" binding:"required"`
	CreatedAt   time.Time `schema:"createdAt"`
	UpdatedAt   time.Time `schema:"updatedAt"`
}

func (s Status) String() string {
	return [...]string{"TODO", "DOING", "DONE"}[s-1]
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String()) // vira JSON string
}

func (p Priority) String() string {
	return [...]string{"LOW", "MEDIUM", "HIGH"}[p-1]
}

func (p Priority) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String()) // vira JSON string
}

type Headers struct {
}

type Params struct {
	ID string `uri:"id" binding:"required,numeric"`
}

type QueryParams struct {
	Status   int    `form:"status" binding:"numeric"`
	Priority int    `form:"priority" binding:"numeric"`
	Sort     string `form:"sort"`
	Order    string `form:"order"`
	Page     int    `form:"page" binding:"numeric,required"`
	Limit    int    `form:"limit" binding:"numeric,required"`
}
