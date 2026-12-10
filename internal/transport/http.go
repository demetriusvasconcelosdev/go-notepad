package transport

import (
	"go-notepad/internal/application"
	"go-notepad/internal/domain"
)

import (
	"encoding/json"

	"net/http"
	"sync"
)

func Handler(s application.Service) http.Handler {
	var lock sync.Mutex
	mux := http.NewServeMux()
	endpoint := func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		w.Header().Set("Content-Type", "application/json")
		id := r.PathValue("id")
		old, found := s.Get(id)
		if id != "" && !found {
			w.WriteHeader(404)
			return
		}
		enc := json.NewEncoder(w)
		switch r.Method {
		case "GET":
			if found {
				enc.Encode(old)
			} else {
				enc.Encode(s.All())
			}
		case "DELETE":
			if s.Delete(id) != nil {
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(204)
		default:
			var v domain.Note
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&v) != nil || !v.Valid() {
				w.WriteHeader(400)
				return
			}
			v, err := s.Save(v, old, found)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			if !found {
				w.WriteHeader(201)
			}
			enc.Encode(v)
		}
	}
	for _, pattern := range []string{"GET /notes", "POST /notes", "GET /notes/{id}", "PUT /notes/{id}", "DELETE /notes/{id}"} {
		mux.HandleFunc(pattern, endpoint)
	}
	return mux
}
