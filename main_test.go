package main

import (
	"go-notepad/internal/application"
	"go-notepad/internal/storage"
	"go-notepad/internal/transport"
)

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Chdir(t.TempDir())
	s := storage.Open()
	h := transport.Handler(application.Service{Repository: s})
	for body, code := range map[string]int{`{"title":"Plan","content":"Book a train"}`: 201, "{}": 400} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/notes", strings.NewReader(body)))
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
	if len(s.All()) != 1 {
		t.Fatal("entry count")
	}
}
