package application

import (
	"crypto/rand"
	"fmt"
	"go-notepad/internal/domain"
	"time"
)

type Repository interface {
	All() []domain.Note
	Get(string) (domain.Note, bool)
	Put(domain.Note) error
	Delete(string) error
}

type Service struct{ Repository }

func (s Service) Save(v, old domain.Note, found bool) (domain.Note, error) {
	v.ID = old.ID
	if !found {
		b := make([]byte, 16)
		rand.Read(b)
		b[6] = b[6]&15 | 64
		b[8] = b[8]&63 | 128
		v.ID = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	}
	if found {
		v.CreatedAt = old.CreatedAt
	} else {
		v.CreatedAt = time.Now().UTC()
	}
	return v, s.Put(v)
}
