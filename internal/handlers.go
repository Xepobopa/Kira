package internal

import "net/http"

// registerRoutes attaches every endpoint to mux. Add new routes here.
func registerRoutes(mux *http.ServeMux, tasks *TasksService, notes *NotesService, food *FoodService) {
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("/mcp", newMCPHandler(tasks, notes, food))
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
