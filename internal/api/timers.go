package api

import (
	"fmt"
	"net/http"
	"time"

	"workout-api/internal/models"
)

func (s *Server) listTimers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.ListTimers())
}

func (s *Server) createTimer(w http.ResponseWriter, r *http.Request) {
	var t models.TimerPreset
	if err := decodeJSON(r, &t); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := s.svc.CreateTimer(t)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) deleteTimer(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := s.svc.DeleteTimer(id); err != nil {
		writeServiceErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// runTimer streams a live interval countdown over Server-Sent Events.
// Try it: curl -N http://localhost:8080/api/timers/1/run
func (s *Server) runTimer(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	preset, err := s.svc.GetTimer(id)
	if err != nil {
		writeServiceErr(w, err)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	type tick struct {
		round     int
		phase     string
		remaining int
	}
	var seq []tick
	for round := 1; round <= preset.Rounds; round++ {
		for x := preset.WorkSeconds; x > 0; x-- {
			seq = append(seq, tick{round, "work", x})
		}
		for x := preset.RestSeconds; x > 0; x-- {
			seq = append(seq, tick{round, "rest", x})
		}
	}

	ctx := r.Context()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for i, t := range seq {
		if i > 0 {
			select {
			case <-ctx.Done(): // client disconnected
				return
			case <-ticker.C:
			}
		}
		fmt.Fprintf(w, "event: tick\ndata: {\"round\":%d,\"phase\":%q,\"remaining\":%d}\n\n",
			t.round, t.phase, t.remaining)
		flusher.Flush()
	}
	fmt.Fprint(w, "event: done\ndata: {\"message\":\"complete\"}\n\n")
	flusher.Flush()
}
