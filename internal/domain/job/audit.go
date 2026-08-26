package job

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

type AuditEvent struct {
	ID           uint64    `json:"id"`
	JobID        string    `json:"jobId"`
	Action       string    `json:"action"`
	Actor        string    `json:"actor"`
	Reason       string    `json:"reason"`
	At           time.Time `json:"at"`
	PreviousHash string    `json:"previousHash"`
	Hash         string    `json:"hash"`
}
type AuditLog struct {
	mu     sync.RWMutex
	events []AuditEvent
}

func NewAuditLog() *AuditLog { return &AuditLog{events: []AuditEvent{}} }
func (l *AuditLog) Append(jobID, action, actor, reason string) AuditEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := AuditEvent{ID: uint64(len(l.events) + 1), JobID: jobID, Action: action, Actor: actor, Reason: reason, At: time.Now().UTC()}
	if len(l.events) > 0 {
		e.PreviousHash = l.events[len(l.events)-1].Hash
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s|%s|%s", e.ID, e.JobID, e.Action, e.Actor, e.Reason, e.PreviousHash)))
	e.Hash = hex.EncodeToString(sum[:])
	l.events = append(l.events, e)
	return e
}
func (l *AuditLog) List(jobID string) []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := []AuditEvent{}
	for _, e := range l.events {
		if jobID == "" || e.JobID == jobID {
			out = append(out, e)
		}
	}
	return out
}
func (l *AuditLog) Verify() error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	prev := ""
	for _, e := range l.events {
		if e.PreviousHash != prev {
			return fmt.Errorf("audit chain broken at %d", e.ID)
		}
		prev = e.Hash
	}
	return nil
}
