package server

import (
	"fmt"
	"sync"
	"time"
)

const familyGiftConflictLogInterval = 5 * time.Minute

type familyGiftConflictEntry struct {
	signature  string
	lastLogged time.Time
}

type familyGiftConflictLimiter struct {
	mu          sync.Mutex
	entries     map[int64]familyGiftConflictEntry
	lastCleanup time.Time
}

func (l *familyGiftConflictLimiter) allow(
	wishID int64,
	signature string,
	now time.Time,
) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.entries == nil {
		l.entries = make(
			map[int64]familyGiftConflictEntry,
		)
	}

	// Remove old entries periodically.
	if now.Sub(l.lastCleanup) >=
		familyGiftConflictLogInterval {

		for id, entry := range l.entries {
			if now.Sub(entry.lastLogged) >=
				2*familyGiftConflictLogInterval {
				delete(l.entries, id)
			}
		}

		l.lastCleanup = now
	}

	entry, exists := l.entries[wishID]

	if exists &&
		entry.signature == signature &&
		now.Sub(entry.lastLogged) <
			familyGiftConflictLogInterval {
		return false
	}

	// Keep memory usage bounded.
	if !exists && len(l.entries) >= 4096 {
		for id := range l.entries {
			delete(l.entries, id)
			break
		}
	}

	l.entries[wishID] = familyGiftConflictEntry{
		signature:  signature,
		lastLogged: now,
	}

	return true
}

func (l *familyGiftConflictLimiter) clear(
	wishID int64,
) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.entries, wishID)
}

func (s *Server) logFamilyGiftConflict(
	message string,
	wishID int64,
	details ...any,
) {
	signature := message +
		fmt.Sprintf("%#v", details)

	if !s.familyGiftConflictLogs.allow(
		wishID,
		signature,
		time.Now(),
	) {
		return
	}

	args := []any{"wish_id", wishID}
	args = append(args, details...)

	s.log.Warn(message, args...)
}
