package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"sync"
	"time"
)

const (
	beaconSessionTTL     = 300 * time.Second
	beaconMaxSessions    = 4096
	beaconReplaySize     = 1024
	beaconSessionIDBytes = 32
)

var ErrBeaconSession = errors.New("unknown or expired beacon session")

type beaconSession struct {
	keys     *BeaconSessionKeys
	expires  time.Time
	outCount uint64
	replay   *BeaconReplayWindow
	clientID string
}

type BeaconSessionStore struct {
	mu       sync.Mutex
	sessions map[string]*beaconSession
}

func NewBeaconSessionStore() *BeaconSessionStore {
	return &BeaconSessionStore{sessions: map[string]*beaconSession{}}
}

func (s *BeaconSessionStore) sweep(now time.Time) {
	for id, entry := range s.sessions {
		if !entry.expires.After(now) {
			delete(s.sessions, id)
		}
	}
}

func (s *BeaconSessionStore) Create(keys *BeaconSessionKeys, clientID string) string {
	raw := make([]byte, beaconSessionIDBytes)
	if _, err := rand.Read(raw); err != nil {
		return ""
	}
	sessionID := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweep(now)
	if len(s.sessions) >= beaconMaxSessions {
		oldest := ""
		var oldestExpiry time.Time
		for id, entry := range s.sessions {
			if oldest == "" || entry.expires.Before(oldestExpiry) {
				oldest, oldestExpiry = id, entry.expires
			}
		}
		delete(s.sessions, oldest)
	}
	s.sessions[sessionID] = &beaconSession{
		keys:     keys,
		expires:  now.Add(beaconSessionTTL),
		outCount: 1,
		replay:   NewBeaconReplayWindow(beaconReplaySize),
		clientID: clientID,
	}
	return sessionID
}

func (s *BeaconSessionStore) getLocked(sessionID string) *beaconSession {
	entry := s.sessions[sessionID]
	if entry == nil {
		return nil
	}
	if !entry.expires.After(time.Now()) {
		delete(s.sessions, sessionID)
		return nil
	}
	return entry
}

func (s *BeaconSessionStore) get(sessionID string) *beaconSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(sessionID)
}

func (s *BeaconSessionStore) Keys(sessionID string) *BeaconSessionKeys {
	entry := s.get(sessionID)
	if entry == nil {
		return nil
	}
	return entry.keys
}

func (s *BeaconSessionStore) BindClient(sessionID, clientID string) bool {
	if clientID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.getLocked(sessionID)
	if entry == nil {
		return false
	}
	if entry.clientID != "" && entry.clientID != clientID {
		return false
	}
	entry.clientID = clientID
	return true
}

func (s *BeaconSessionStore) SealToBeacon(sessionID string, plaintext []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.getLocked(sessionID)
	if entry == nil {
		return nil, ErrBeaconSession
	}
	entry.outCount++
	return BeaconSealFrame(entry.keys, beaconDirectionC2B, entry.outCount, plaintext, nil)
}

func (s *BeaconSessionStore) OpenFromBeacon(sessionID string, frame []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.getLocked(sessionID)
	if entry == nil {
		return nil, ErrBeaconSession
	}
	return BeaconOpenFrame(entry.keys, beaconDirectionB2C, frame, nil, entry.replay)
}

func (s *BeaconSessionStore) Drop(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

func EncodeHandshakeResponse(reply []byte, sessionID string) map[string]any {
	return map[string]any{
		"protocol":   BeaconProtocolID,
		"session_id": sessionID,
		"reply":      string(reply),
		"reply_b64":  base64.StdEncoding.EncodeToString(reply),
	}
}

func BeaconNewCounter() (uint64, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(raw[:])&((1<<62)-1) + 1, nil
}
