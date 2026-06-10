package httpnet

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const maxJSONBodyBytes = 1 << 20 // 1 MiB body limit

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type createTaskRequest struct {
	Title string `json:"title"`
}

// TaskAPI implements a thread-safe REST API using Go 1.22+ enhanced http.ServeMux routing.
type TaskAPI struct {
	mu    sync.RWMutex
	seq   int
	tasks map[string]Task
}

func NewTaskAPI() *TaskAPI {
	return &TaskAPI{tasks: make(map[string]Task)}
}

// Routes registers all REST endpoints on a standard library http.ServeMux.
func (api *TaskAPI) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /tasks", api.listTasks)
	mux.HandleFunc("POST /tasks", api.createTask)
	mux.HandleFunc("GET /tasks/{id}", api.getTask)
	mux.HandleFunc("DELETE /tasks/{id}", api.deleteTask)
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("simulated handler crash")
	})
	return mux
}

func (api *TaskAPI) createTask(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createTaskRequest
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must contain a single JSON object"})
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	api.mu.Lock()
	api.seq++
	t := Task{ID: fmt.Sprintf("task-%d", api.seq), Title: req.Title}
	api.tasks[t.ID] = t
	api.mu.Unlock()

	writeJSON(w, http.StatusCreated, t)
}

func (api *TaskAPI) listTasks(w http.ResponseWriter, _ *http.Request) {
	api.mu.RLock()
	out := make([]Task, 0, len(api.tasks))
	for _, t := range api.tasks {
		out = append(out, t)
	}
	api.mu.RUnlock()

	slices.SortFunc(out, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })
	writeJSON(w, http.StatusOK, out)
}

func (api *TaskAPI) getTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	api.mu.RLock()
	t, ok := api.tasks[id]
	api.mu.RUnlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (api *TaskAPI) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	api.mu.Lock()
	_, ok := api.tasks[id]
	if ok {
		delete(api.tasks, id)
	}
	api.mu.Unlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// NewProductionServer constructs an *http.Server with explicit Slowloris & keep-alive timeouts.
func NewProductionServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// RunServer serves requests until the context ends and then drains active handlers.
func RunServer(ctx context.Context, server *http.Server) error {
	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()
	select {
	case err := <-stopped:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(drain); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-stopped; err != http.ErrServerClosed {
			return err
		}
		return nil
	}
}
