// Package state records what the supervisor is doing so `remotekeeper status`
// (a separate process) can show it.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Status values.
const (
	Starting   = "starting"
	Connecting = "connecting"
	Connected  = "connected"
	Running    = "running" // agy daemon reported running
	Backoff    = "backoff" // waiting before restart
	Error      = "error"
	Stopped    = "stopped"
	Disabled   = "disabled"
)

// Instance is the observed state of one instance.
type Instance struct {
	Name         string    `json:"name"`
	Agent        string    `json:"agent"`
	Dir          string    `json:"dir,omitempty"`
	Status       string    `json:"status"`
	PID          int       `json:"pid,omitempty"`
	StartedAt    time.Time `json:"started_at,omitempty"`
	Restarts     int       `json:"restarts"`
	LastExit     string    `json:"last_exit,omitempty"`
	LastError    string    `json:"last_error,omitempty"`
	Hint         string    `json:"hint,omitempty"`
	Capacity     string    `json:"capacity,omitempty"`
	SessionURL   string    `json:"session_url,omitempty"`
	LastOutputAt time.Time `json:"last_output_at,omitempty"`
	NextRetryAt  time.Time `json:"next_retry_at,omitempty"`
	CheckedAt    time.Time `json:"checked_at,omitempty"`
}

// File is the on-disk state.
type File struct {
	SupervisorPID int                  `json:"supervisor_pid"`
	StartedAt     time.Time            `json:"started_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	Instances     map[string]*Instance `json:"instances"`
}

// Sorted returns instances ordered by name.
func (f *File) Sorted() []*Instance {
	out := make([]*Instance, 0, len(f.Instances))
	for _, in := range f.Instances {
		out = append(out, in)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Store is the supervisor-side writer.
type Store struct {
	mu   sync.Mutex
	path string
	f    File

	// onNeedsUser is called (outside the lock) when an instance first
	// reaches an error that only the user can fix (status error with a
	// hint). It is called again only after the instance recovered or the
	// hint changed, so the user is told once, not on every retry.
	onNeedsUser func(name, hint string)
	notified    map[string]string
}

// OnNeedsUser sets the function told when an instance needs the user.
func (s *Store) OnNeedsUser(fn func(name, hint string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onNeedsUser = fn
}

// Path returns the state file path inside dir.
func Path(dir string) string { return filepath.Join(dir, "state.json") }

// NewStore creates a fresh state for this supervisor run.
func NewStore(dir string) *Store {
	now := time.Now()
	return &Store{
		path: Path(dir),
		f: File{
			SupervisorPID: os.Getpid(),
			StartedAt:     now,
			UpdatedAt:     now,
			Instances:     map[string]*Instance{},
		},
	}
}

// Update applies fn to the named instance and persists the file.
func (s *Store) Update(name string, fn func(*Instance)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	in, ok := s.f.Instances[name]
	if !ok {
		in = &Instance{Name: name}
		s.f.Instances[name] = in
	}
	fn(in)
	s.f.UpdatedAt = time.Now()
	_ = s.writeLocked()
	if call := s.needsUserLocked(in); call != nil {
		s.mu.Unlock()
		call()
		s.mu.Lock()
	}
}

// needsUserLocked decides whether the user should be told about in now.
func (s *Store) needsUserLocked(in *Instance) func() {
	if s.notified == nil {
		s.notified = map[string]string{}
	}
	switch in.Status {
	case Connected, Running, Stopped, Disabled:
		delete(s.notified, in.Name)
		return nil
	case Error:
		if in.Hint == "" || s.notified[in.Name] == in.Hint || s.onNeedsUser == nil {
			return nil
		}
		s.notified[in.Name] = in.Hint
		fn, name, hint := s.onNeedsUser, in.Name, in.Hint
		return func() { fn(name, hint) }
	}
	return nil
}

func (s *Store) writeLocked() error {
	b, err := json.MarshalIndent(&s.f, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Remove drops an instance from the state.
func (s *Store) Remove(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.f.Instances, name)
	s.f.UpdatedAt = time.Now()
	_ = s.writeLocked()
}

// Snapshot returns a deep copy of the current state.
func (s *Store) Snapshot() File {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.f
	f.Instances = make(map[string]*Instance, len(s.f.Instances))
	for k, v := range s.f.Instances {
		c := *v
		f.Instances[k] = &c
	}
	return f
}

// Read loads the state file written by a supervisor.
func Read(dir string) (*File, error) {
	b, err := os.ReadFile(Path(dir))
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Instances == nil {
		f.Instances = map[string]*Instance{}
	}
	return &f, nil
}
