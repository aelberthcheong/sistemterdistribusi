package mr

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"time"
)

//go:embed ui.html
var uiPage []byte

type uiTask struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

func uiTasks(tasks []task) []uiTask {
	out := make([]uiTask, len(tasks))
	for i, t := range tasks {
		s := "menunggu"
		switch {
		case t.state == completed:
			s = "selesai"
		case t.state == inProgress && time.Since(t.startedAt) > taskTimeout:
			s = "terlambat"
		case t.state == inProgress:
			s = "dikerjakan"
		}
		out[i] = uiTask{State: s}
		if t.filename != "" {
			out[i].Name = filepath.Base(t.filename)
		}
	}
	return out
}

// ServeUI starts a read-only web page that shows the task states.
func (c *Coordinator) ServeUI(addr string) error {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiPage)
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		s := map[string][]uiTask{"map": uiTasks(c.mapTasks), "reduce": uiTasks(c.reduceTasks)}
		c.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})
	go http.Serve(l, mux)
	return nil
}
