package config

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var slotIDCounter atomic.Int64

// UserItem represents an authorized client account on the proxy.
type UserItem struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	Password       string    `json:"password"`
	MaxConnections int       `json:"max_connections"` // 0 = unlimited
	Enabled        bool      `json:"enabled"`
	CreatedAt      time.Time `json:"created_at"`
	LastLogin      time.Time `json:"last_login,omitempty"`
}

// lastLoginPersistInterval throttles disk writes caused by login tracking,
// since player apps authenticate on nearly every request.
const lastLoginPersistInterval = time.Minute

// UserSlot represents an active streaming session for a user.
type UserSlot struct {
	ID           string             `json:"id"`
	IP           string             `json:"ip"`
	StreamID     string             `json:"stream_id"`
	StreamURL    string             `json:"stream_url"`
	StartedAt    time.Time          `json:"started_at"`
	LastActiveAt time.Time          `json:"last_active_at"`
	ActiveReqs   int                `json:"-"`
	Cancel       context.CancelFunc `json:"-"`
}

// UserSlots tracks active concurrent streaming slots for a user.
type UserSlots struct {
	mu    sync.Mutex
	slots []*UserSlot
}

const sessionGracePeriod = 20 * time.Second

func cleanStreamID(id string) string {
	id = strings.TrimSpace(id)
	for _, sfx := range []string{".ts", ".m3u8", ".mp4", ".mkv", ".avi", ".webm"} {
		id = strings.TrimSuffix(id, sfx)
	}
	return id
}

func isSameStream(idA, urlA, idB, urlB string) bool {
	cA := cleanStreamID(idA)
	cB := cleanStreamID(idB)
	if cA != "" && cB != "" && cA == cB {
		return true
	}
	if urlA != "" && urlB != "" {
		if urlA == urlB || filepath.Base(urlA) == filepath.Base(urlB) {
			return true
		}
	}
	return false
}

func (s *UserSlots) pruneExpiredUnlocked() {
	now := time.Now()
	var kept []*UserSlot
	for _, sl := range s.slots {
		if sl.ActiveReqs > 0 || now.Sub(sl.LastActiveAt) <= sessionGracePeriod {
			kept = append(kept, sl)
		} else {
			if sl.Cancel != nil {
				sl.Cancel()
			}
		}
	}
	s.slots = kept
}

// ActiveCount returns current active streaming connections.
func (s *UserSlots) ActiveCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneExpiredUnlocked()
	return len(s.slots)
}

// Acquire attempts to claim a streaming slot. If max > 0 and limit is reached:
// - If the request is from the same IP continuing the same stream (VOD chunk / live reconnect), it reuses the session.
// - If from the same IP switching to a different stream, the old stream is replaced.
// - If from a different IP (concurrent limit reached), returns false.
func (s *UserSlots) Acquire(maxLimit int, clientIP string, streamID, streamURL string, cancel context.CancelFunc) (*UserSlot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneExpiredUnlocked()

	// 1. Check if same device is continuing to watch the same stream (VOD range chunk or live reconnect)
	for _, sl := range s.slots {
		if sl.IP == clientIP && isSameStream(sl.StreamID, sl.StreamURL, streamID, streamURL) {
			sl.LastActiveAt = time.Now()
			sl.ActiveReqs++
			if cancel != nil {
				sl.Cancel = cancel
			}
			if streamURL != "" {
				sl.StreamURL = streamURL
			}
			return sl, true
		}
	}

	// 2. If connection limit is reached, evict an older slot from the same IP first (e.g. zapping/reconnect)
	if maxLimit > 0 && len(s.slots) >= maxLimit {
		sameIPIdx := -1
		for i, sl := range s.slots {
			if sl.IP == clientIP {
				sameIPIdx = i
				break
			}
		}

		if sameIPIdx >= 0 {
			old := s.slots[sameIPIdx]
			if old.Cancel != nil {
				old.Cancel()
			}
			s.slots = append(s.slots[:sameIPIdx], s.slots[sameIPIdx+1:]...)
			log.Printf("[iptv-proxy] User stream switch: IP %s changed from %s to %s", clientIP, old.StreamID, streamID)
		} else {
			// Limit exceeded by another device/IP
			return nil, false
		}
	}

	// 3. Create new session
	now := time.Now()
	slot := &UserSlot{
		ID:           fmt.Sprintf("slot_%d_%d", now.UnixNano(), slotIDCounter.Add(1)),
		IP:           clientIP,
		StreamID:     streamID,
		StreamURL:    streamURL,
		StartedAt:    now,
		LastActiveAt: now,
		ActiveReqs:   1,
		Cancel:       cancel,
	}
	s.slots = append(s.slots, slot)
	return slot, true
}

// Release marks an active stream request finished while preserving the session during grace period.
func (s *UserSlots) Release(slot *UserSlot) {
	if slot == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sl := range s.slots {
		if sl == slot || sl.ID == slot.ID {
			if sl.ActiveReqs > 0 {
				sl.ActiveReqs--
			}
			sl.LastActiveAt = time.Now()
			return
		}
	}
}

// GetActiveSlots returns a copy of current active slots.
func (s *UserSlots) GetActiveSlots() []UserSlot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneExpiredUnlocked()
	res := make([]UserSlot, len(s.slots))
	for i, sl := range s.slots {
		res[i] = *sl
	}
	return res
}

// UserManager manages persistent users and runtime connection slots.
type UserManager struct {
	sync.RWMutex
	Path           string
	Users          []UserItem
	userIndex      map[string]int        // username -> index in Users slice (O(1) lookup)
	slots          map[string]*UserSlots // keyed by username
	persistPending atomic.Bool
}

// NewUserManager initializes the user manager and loads users from disk.
func NewUserManager(path string, defaultUser, defaultPassword string) *UserManager {
	m := &UserManager{
		Path:      path,
		Users:     []UserItem{},
		userIndex: make(map[string]int),
		slots:     make(map[string]*UserSlots),
	}
	m.Load(defaultUser, defaultPassword)
	return m
}

func (m *UserManager) rebuildUserIndexUnlocked() {
	m.userIndex = make(map[string]int, len(m.Users))
	for i := range m.Users {
		m.userIndex[m.Users[i].Username] = i
	}
}

// getUserSlots returns or initializes UserSlots for a username.
func (m *UserManager) getUserSlots(username string) *UserSlots {
	m.RLock()
	if s, ok := m.slots[username]; ok {
		m.RUnlock()
		return s
	}
	m.RUnlock()

	m.Lock()
	defer m.Unlock()
	if s, ok := m.slots[username]; ok {
		return s
	}
	s := &UserSlots{}
	m.slots[username] = s
	return s
}

// Load loads users from users.json, falling back to defaultUser if empty.
func (m *UserManager) Load(defaultUser, defaultPassword string) {
	m.Lock()
	defer m.Unlock()

	file, err := os.Open(m.Path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[iptv-proxy] users file not found at %s, initializing default account %q", m.Path, defaultUser)
		} else {
			log.Printf("[iptv-proxy] error opening users file at %s: %v", m.Path, err)
		}
		if defaultUser != "" {
			m.Users = []UserItem{
				{
					ID:             "user_default",
					Username:       defaultUser,
					Password:       defaultPassword,
					MaxConnections: 0, // unlimited default
					Enabled:        true,
					CreatedAt:      time.Now(),
				},
			}
			m.rebuildUserIndexUnlocked()
			_ = m.saveUnlocked()
		}
		return
	}
	defer file.Close()

	bytes, err := ioutil.ReadAll(file)
	if err != nil {
		log.Printf("[iptv-proxy] error reading users file at %s: %v", m.Path, err)
		return
	}

	var users []UserItem
	if err := json.Unmarshal(bytes, &users); err != nil {
		log.Printf("[iptv-proxy] error parsing users file at %s: %v", m.Path, err)
		return
	}

	if len(users) == 0 && defaultUser != "" {
		users = append(users, UserItem{
			ID:             "user_default",
			Username:       defaultUser,
			Password:       defaultPassword,
			MaxConnections: 0,
			Enabled:        true,
			CreatedAt:      time.Now(),
		})
		m.Users = users
		m.rebuildUserIndexUnlocked()
		_ = m.saveUnlocked()
		return
	}

	m.Users = users
	m.rebuildUserIndexUnlocked()
	log.Printf("[iptv-proxy] Loaded %d users successfully from %s", len(m.Users), m.Path)
}

func (m *UserManager) saveUnlocked() error {
	bytes, err := json.MarshalIndent(m.Users, "", "  ")
	if err != nil {
		return err
	}

	err = WriteFileAtomic(m.Path, bytes, 0600)
	if err != nil {
		log.Printf("[iptv-proxy] error saving users to %s: %v", m.Path, err)
		return err
	}
	log.Printf("[iptv-proxy] Saved %d users to %s successfully", len(m.Users), m.Path)
	return nil
}

// Save writes users list to disk.
func (m *UserManager) Save(users []UserItem) error {
	m.Lock()
	defer m.Unlock()
	// Preserve login history that the caller may not carry (e.g. bulk saves from the UI).
	for i := range users {
		for _, existing := range m.Users {
			if existing.ID == users[i].ID && existing.LastLogin.After(users[i].LastLogin) {
				users[i].LastLogin = existing.LastLogin
				break
			}
		}
	}
	m.Users = users
	m.rebuildUserIndexUnlocked()
	return m.saveUnlocked()
}

// Authenticate checks username and password against active users.
func (m *UserManager) Authenticate(username, password string) (*UserItem, bool) {
	m.RLock()
	defer m.RUnlock()

	if m.userIndex != nil {
		idx, ok := m.userIndex[username]
		if !ok || idx < 0 || idx >= len(m.Users) {
			return nil, false
		}
		u := m.Users[idx]
		if !u.Enabled {
			return nil, false
		}
		if subtle.ConstantTimeCompare([]byte(u.Password), []byte(password)) == 1 {
			copyU := u
			return &copyU, true
		}
		return nil, false
	}

	for _, u := range m.Users {
		if !u.Enabled {
			continue
		}
		userMatch := subtle.ConstantTimeCompare([]byte(u.Username), []byte(username)) == 1
		passMatch := subtle.ConstantTimeCompare([]byte(u.Password), []byte(password)) == 1
		if userMatch && passMatch {
			copyU := u
			return &copyU, true
		}
	}
	return nil, false
}

// RecordLogin stores the time of the latest successful player authentication.
// The in-memory value is always refreshed; disk writes are throttled and asynchronous.
func (m *UserManager) RecordLogin(username string) {
	m.Lock()
	now := time.Now()
	persist := false
	if idx, ok := m.userIndex[username]; ok && idx >= 0 && idx < len(m.Users) {
		persist = now.Sub(m.Users[idx].LastLogin) >= lastLoginPersistInterval
		m.Users[idx].LastLogin = now
	} else {
		for i := range m.Users {
			if m.Users[i].Username != username {
				continue
			}
			persist = now.Sub(m.Users[i].LastLogin) >= lastLoginPersistInterval
			m.Users[i].LastLogin = now
			break
		}
	}
	if !persist || !m.persistPending.CompareAndSwap(false, true) {
		m.Unlock()
		return
	}
	m.Unlock()

	go func() {
		defer m.persistPending.Store(false)
		m.Lock()
		defer m.Unlock()
		_ = m.saveUnlocked()
	}()
}

// GetUserByUsername finds a user by username.
func (m *UserManager) GetUserByUsername(username string) (*UserItem, bool) {
	m.RLock()
	defer m.RUnlock()
	if m.userIndex != nil {
		if idx, ok := m.userIndex[username]; ok && idx >= 0 && idx < len(m.Users) {
			copyU := m.Users[idx]
			return &copyU, true
		}
		return nil, false
	}
	for _, u := range m.Users {
		if u.Username == username {
			copyU := u
			return &copyU, true
		}
	}
	return nil, false
}

// GetUsers returns all users.
func (m *UserManager) GetUsers() []UserItem {
	m.RLock()
	defer m.RUnlock()
	res := make([]UserItem, len(m.Users))
	copy(res, m.Users)
	return res
}

// AcquireSlot claims a stream slot for a user, enforcing MaxConnections.
func (m *UserManager) AcquireSlot(username, clientIP string, streamID, streamURL string, cancel context.CancelFunc) (*UserSlot, bool) {
	u, ok := m.GetUserByUsername(username)
	if !ok || !u.Enabled {
		return nil, false
	}
	slots := m.getUserSlots(username)
	return slots.Acquire(u.MaxConnections, clientIP, streamID, streamURL, cancel)
}

// ReleaseSlot releases a stream slot.
func (m *UserManager) ReleaseSlot(username string, slot *UserSlot) {
	slots := m.getUserSlots(username)
	slots.Release(slot)
}

// ActiveConnections returns the number of active streams for a user.
func (m *UserManager) ActiveConnections(username string) int {
	slots := m.getUserSlots(username)
	return slots.ActiveCount()
}

// GetAllActiveSlots returns all active streaming sessions across all users.
func (m *UserManager) GetAllActiveSlots() map[string][]UserSlot {
	m.RLock()
	defer m.RUnlock()

	all := make(map[string][]UserSlot)
	for username, s := range m.slots {
		slots := s.GetActiveSlots()
		if len(slots) > 0 {
			all[username] = slots
		}
	}
	return all
}
