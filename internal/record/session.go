package record

import (
	"context"
	"fmt"
	"image"
	"log"
	"sync"
	"time"

	"github.com/nickheyer/discoshot/internal/detect"
	"github.com/nickheyer/discoshot/pkg/frame"
)

// SessionState represents the recording state machine.
type SessionState int

const (
	StateIdle SessionState = iota
	StateRecording
	StateEncoding
	StateDone
	StateError
)

func (s SessionState) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateRecording:
		return "recording"
	case StateEncoding:
		return "encoding"
	case StateDone:
		return "done"
	case StateError:
		return "error"
	default:
		return "unknown"
	}
}

// Session manages a recording session from start to encoded output.
type Session struct {
	mu        sync.Mutex
	state     SessionState
	recorder  Recorder
	env       *detect.Environment
	cancel    context.CancelFunc
	frames    chan *frame.Frame
	startTime time.Time
	err       error

	// Stats
	FrameCount  int
	DroppedCount int
	Duration    time.Duration
}

// NewSession creates a recording session using the best available recorder.
func NewSession(env *detect.Environment) *Session {
	s := &Session{
		state: StateIdle,
		env:   env,
	}

	// Try recorders in priority order
	recorders := []Recorder{
		&ScreencopyStream{},
		&X11Recorder{},
	}

	for _, r := range recorders {
		if r.Available(env) {
			s.recorder = r
			log.Printf("record: using %s", r.Name())
			break
		}
	}

	return s
}

// State returns the current session state.
func (s *Session) State() SessionState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Err returns any error from the session.
func (s *Session) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Start begins recording.
func (s *Session) Start(region *image.Rectangle) (<-chan *frame.Frame, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != StateIdle {
		return nil, fmt.Errorf("cannot start: state is %s", s.state)
	}
	if s.recorder == nil {
		return nil, fmt.Errorf("no recording backend available")
	}

	s.frames = make(chan *frame.Frame, 30) // buffer ~1 second at 30fps
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.state = StateRecording
	s.startTime = time.Now()

	go func() {
		if err := s.recorder.Start(ctx, region, s.frames); err != nil {
			s.mu.Lock()
			s.err = err
			s.state = StateError
			s.mu.Unlock()
		}
	}()

	return s.frames, nil
}

// Stop ends recording.
func (s *Session) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != StateRecording {
		return fmt.Errorf("cannot stop: state is %s", s.state)
	}

	s.Duration = time.Since(s.startTime)
	s.state = StateEncoding

	if s.cancel != nil {
		s.cancel()
	}

	if err := s.recorder.Stop(); err != nil {
		s.err = err
		s.state = StateError
		return err
	}

	s.state = StateDone
	return nil
}

// Close releases all resources.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel != nil {
		s.cancel()
	}
	if s.recorder != nil {
		return s.recorder.Close()
	}
	return nil
}
