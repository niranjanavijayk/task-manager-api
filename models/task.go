package models

// Task is the data we store and send back to the client.
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// TaskInput is the JSON the client sends when creating or updating a task.
// The `binding` tag holds the validation rules:
//   - required : title must be present
//   - min=3    : title must have at least 3 characters
type TaskInput struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}
