package sessionrun

import (
	"errors"
	sessiontemplate "pomodoro/internal/session-template"
	"time"

	"github.com/google/uuid"
)

var (
	ErrSessionRunning = errors.New("session already running")
	ErrSessionPaused  = errors.New("session already paused")
	ErrSessionEnded   = errors.New("session already ended")
)

type SessionStatistics struct {
	skippedBlocks  []sessiontemplate.Block
	totalPauseTime time.Duration
}

type SessionRun struct {
	id             uuid.UUID
	blocks         []sessiontemplate.Block
	blockStartTime time.Time
	pauseStartTime time.Time
	activeIndex    int
	stats          SessionStatistics
	state          SessionPhase
}

type SessionPhase string

var (
	Idle                 SessionPhase = "Idle"
	Running              SessionPhase = "Running"
	AwaitingConfirmation SessionPhase = "AwaitingConfirmation"
	Paused               SessionPhase = "Paused"
	Overtime             SessionPhase = "Overtime"
	Ended                SessionPhase = "Ended"
)

type SessionState struct {
	ActiveBlock sessiontemplate.Block
	DisplayTime time.Duration
	Phase       SessionPhase

	CanSkip    bool
	CanConfirm bool
	CanPause   bool
}

func CreateSessionRun(sessionTemplate sessiontemplate.SessionTemplate) (SessionRun, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return SessionRun{}, err
	}

	var sessionRun SessionRun = SessionRun{
		id:          id,
		activeIndex: 0,
		blocks:      sessionTemplate.GetBlocks(),
		state:       Idle,
	}
	return sessionRun, nil
}

func (s *SessionRun) Start() {
	s.state = Running
	s.blockStartTime = time.Now()
}

func (s *SessionRun) Pause() error {
	if s.state == Paused {
		return ErrSessionPaused
	}
	s.state = Paused
	s.pauseStartTime = time.Now()
	return nil
}

func (s *SessionRun) Resume() error {
	if s.state == Running {
		return ErrSessionRunning
	}
	s.state = Running
	s.stats.totalPauseTime += time.Since(s.pauseStartTime)
	s.blockStartTime = s.blockStartTime.Add(time.Since(s.pauseStartTime))
	s.pauseStartTime = time.Time{}
	return nil
}

func (s *SessionRun) GetState() SessionState {
	if s.state == Idle || s.state == Ended {
		return SessionState{
			Phase: s.state,
		}
	}

	activeBlock := s.blocks[s.activeIndex]
	phase := Running

	now := time.Now()

	if !s.pauseStartTime.IsZero() {
		phase = Paused
		now = s.pauseStartTime
	}

	displayTime := activeBlock.GetDuration() - now.Sub(s.blockStartTime)

	if displayTime <= 0 && displayTime > -5*time.Second && phase != Paused {
		phase = AwaitingConfirmation
		displayTime = 5*time.Second + displayTime
	} else if displayTime <= -5*time.Second && phase != Paused {
		phase = Overtime
		displayTime = -displayTime - 5*time.Second
	}

	canSkip := phase == Running
	canConfirm := phase == AwaitingConfirmation || phase == Overtime
	canPause := phase == Running || phase == Overtime

	return SessionState{
		ActiveBlock: activeBlock,
		Phase:       phase,
		DisplayTime: displayTime,

		CanSkip:    canSkip,
		CanConfirm: canConfirm,
		CanPause:   canPause,
	}
}

func (s *SessionRun) GetRemainingTime() (time.Duration, error) {
	block, err := s.GetActiveBlock()
	if err != nil {
		return 0, err
	}

	now := time.Now()

	if !s.pauseStartTime.IsZero() {
		now = s.pauseStartTime
	}

	return block.GetDuration() - now.Sub(s.blockStartTime), nil
}

func (s *SessionRun) ConfirmBlock() error {
	if s.state == Ended {
		return ErrSessionEnded
	}

	s.advanceBlocks()

	return nil
}

func (s *SessionRun) SkipBlock() error {
	block, err := s.GetActiveBlock()
	if err != nil {
		return ErrSessionEnded
	}

	s.stats.skippedBlocks = append(s.stats.skippedBlocks, block)

	s.advanceBlocks()

	return nil
}

func (s *SessionRun) GetActiveBlock() (sessiontemplate.Block, error) {
	if s.state == Ended {
		return sessiontemplate.Block{}, ErrSessionEnded
	}
	return s.blocks[s.activeIndex], nil
}

func (s *SessionRun) advanceBlocks() {
	if s.isLastBlock() {
		s.state = Ended
		return
	}
	s.activeIndex++
	s.blockStartTime = time.Now()
}

func (s *SessionRun) isLastBlock() bool {
	return s.activeIndex >= len(s.blocks)-1
}

func (s *SessionRun) IsEnded() bool {
	return s.state == Ended
}

func (s *SessionRun) GetStats() SessionStatistics {
	return s.stats
}
