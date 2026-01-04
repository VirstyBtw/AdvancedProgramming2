package model

type Status string

const (
	Pending    Status = "PENDING"
	InProgress Status = "IN_PROGRESS"
	Done       Status = "DONE"
)

type Task struct {
	ID      string `json:"id"`
	Payload string `json:"payload,omitempty"`
	Status  Status `json:"status"`
}
