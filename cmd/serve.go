package cmd

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/simple-demo-app-for-bmad/todo/internal/api"
	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/spf13/cobra"
)

// WebFS must be set by the root package (main) before Execute() is called.
// It should contain the contents of web/dist (the compiled React SPA).
// Until Epic 8 is built, main.go supplies the embedded placeholder.
var WebFS fs.FS

var servePort int

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP API server",
	Long: `serve starts a chi HTTP server that exposes all task operations as a JSON REST API.

Endpoints:
  GET    /health                        liveness check
  GET    /api/tasks[?filter=...]        list tasks (filter: all, incomplete, completed, overdue)
  POST   /api/tasks                     create a task
  PATCH  /api/tasks/{id}/complete       mark a task done
  PATCH  /api/tasks/{id}/uncomplete     mark a task incomplete
  DELETE /api/tasks/{id}               delete one task
  DELETE /api/tasks                     purge all tasks (requires {"confirm":"purge-all"} body)
  GET    /                              serves the embedded web UI

The server listens on 127.0.0.1:8080 by default (configurable via --port or [server] in config).
Only one todo process can hold the task store lock at a time.`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runServe,
}

func init() {
	serveCmd.Flags().IntVar(&servePort, "port", 0, "override listen port (default from config or 8080)")
	rootCmd.AddCommand(serveCmd)
}

func runServe(cmd *cobra.Command, args []string) error {
	cfgPath, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "serve: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: cfgPath})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "serve: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)

	// --port flag overrides config
	if cmd.Flags().Changed("port") {
		cfg.Server.Port = servePort
	}

	addr := cfg.ServerAddr()

	// Guard: WebFS must be set by the root package (main) before serving
	if WebFS == nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "serve: web UI filesystem not initialised\n")
		return fmt.Errorf("serve: web UI filesystem not initialised")
	}

	h := api.NewHandler(storePath)
	r := chi.NewRouter()

	// Health check
	r.Get("/health", h.Health)

	// API routes
	r.Route("/api/tasks", func(r chi.Router) {
		r.Get("/", h.ListTasks)
		r.Post("/", h.CreateTask)
		r.Delete("/", h.PurgeTasks)
		r.Patch("/{id}/complete", h.CompleteTask)
		r.Patch("/{id}/uncomplete", h.UncompleteTask)
		r.Delete("/{id}", h.DeleteTask)
	})

	// Static file server — serve embedded web/dist at root
	fileServer := http.FileServer(http.FS(WebFS))
	r.Handle("/*", fileServer)

	fmt.Fprintf(cmd.OutOrStdout(), "Listening on http://%s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "serve: %v\n", err)
		return err
	}
	return nil
}
