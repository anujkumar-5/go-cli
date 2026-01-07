package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Tags        []string  `json:"tags,omitempty"`
	DueDate     string    `json:"due_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Store struct {
	filePath string
	mu       sync.RWMutex
	tasks    []Task
	nextID   int
}

func NewStore() (*Store, error) {
	var storePath string
	
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	storePath = filepath.Join(home, ".taskctl", "tasks.json")

	store := &Store{
		filePath: storePath,
		tasks:    []Task{},
		nextID:   1,
	}

	if err := store.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	return store, nil
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return nil
	}

	if err := json.Unmarshal(data, &s.tasks); err != nil {
		return err
	}

	for _, t := range s.tasks {
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}

	return nil
}

func (s *Store) save() error {
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

func (s *Store) AddTask(t *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = s.nextID
	s.nextID++
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()

	s.tasks = append(s.tasks, *t)

	return s.save()
}

func (s *Store) GetTasks() ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.tasks, nil
}

func (s *Store) UpdateTask(id int, status, priority, description, dueDate string, 
	updateStatus, updatePriority, updateDescription, updateDue bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.tasks {
		if s.tasks[i].ID == id {
			if updateStatus {
				s.tasks[i].Status = status
			}
			if updatePriority {
				s.tasks[i].Priority = priority
			}
			if updateDescription {
				s.tasks[i].Description = description
			}
			if updateDue {
				s.tasks[i].DueDate = dueDate
			}
			
			s.tasks[i].UpdatedAt = time.Now()
			return s.save()
		}
	}

	return nil
}

func (s *Store) DeleteTask(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return s.save()
		}
	}

	return nil
}
