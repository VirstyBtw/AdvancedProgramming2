package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"Assignment2/internal/model"
	"Assignment2/internal/queue"
	"Assignment2/internal/store"
	"Assignment2/internal/worker"
)

type API struct {
	repo  *store.Repository[string, *model.Task]
	queue *queue.Queue[string]
	stats *worker.Stats
}

func NewAPI(
	repo *store.Repository[string, *model.Task],
	queue *queue.Queue[string],
	stats *worker.Stats,
) *API {
	return &API{repo, queue, stats}
}

func (a *API) Register(mux *http.ServeMux) {
	mux.HandleFunc("/tasks", a.tasks)
	mux.HandleFunc("/tasks/", a.taskByID)
	mux.HandleFunc("/stats", a.statsHandler)
}

func (a *API) tasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		var req struct {
			Payload string `json:"payload"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
			return
		}

		a.stats.Mu.Lock()
		a.stats.Submitted++
		id := fmt.Sprintf("task-%d", a.stats.Submitted)
		a.stats.Mu.Unlock()

		task := &model.Task{
			ID:      id,
			Payload: req.Payload,
			Status:  model.Pending,
		}

		a.repo.Set(id, task)
		a.queue.Push(id)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": id})

	case http.MethodGet:
		json.NewEncoder(w).Encode(a.repo.GetAll())

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *API) taskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/tasks/")
	task, ok := a.repo.Get(id)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "task not found"})
		return
	}
	json.NewEncoder(w).Encode(task)
}

func (a *API) statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	a.stats.Mu.Lock()
	defer a.stats.Mu.Unlock()

	json.NewEncoder(w).Encode(map[string]int{
		"submitted":   a.stats.Submitted,
		"completed":   a.stats.Completed,
		"in_progress": a.stats.InProgress,
	})
}
