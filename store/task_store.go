package store

import (
	"errors"
	"sort"
	"sync"

	"task-manager-api/models"
)

// ErrNotFound is returned when a task ID does not exist.
var ErrNotFound = errors.New("task not found")

// TaskStore keeps all tasks in memory (no database needed).
type TaskStore struct {
	mu     sync.Mutex          // protects the map when requests run at the same time
	tasks  map[int]models.Task // id -> task
	nextID int                 // the ID given to the next new task
}

// NewTaskStore creates an empty store.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

// GetAll returns every task, ordered by ID.
func (s *TaskStore) GetAll() []models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]models.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// GetByID returns one task or ErrNotFound.
func (s *TaskStore) GetByID(id int) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]
	if !ok {
		return models.Task{}, ErrNotFound
	}
	return t, nil
}

// Create adds a new task and gives it a unique ID.
func (s *TaskStore) Create(in models.TaskInput) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := models.Task{
		ID:          s.nextID,
		Title:       in.Title,
		Description: in.Description,
		Completed:   in.Completed,
	}
	s.tasks[t.ID] = t
	s.nextID++
	return t
}

// Update replaces the fields of an existing task.
func (s *TaskStore) Update(id int, in models.TaskInput) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return models.Task{}, ErrNotFound
	}
	t := models.Task{
		ID:          id,
		Title:       in.Title,
		Description: in.Description,
		Completed:   in.Completed,
	}
	s.tasks[id] = t
	return t, nil
}

// Delete removes a task or returns ErrNotFound.
func (s *TaskStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
