package internal

import "net/http"

// registerRoutes attaches every endpoint to mux. Add new routes here.
func registerRoutes(mux *http.ServeMux, users *UsersService, tasks *TasksService, notes *NotesService) {
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("/mcp", newMCPHandler(users, tasks, notes))
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
