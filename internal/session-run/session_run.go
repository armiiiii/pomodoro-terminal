package sessionrun

import (
	sessiontemplate "pomodoro/internal/session-template"
	"time"

	"github.com/google/uuid"
)

func CreateSessionRun(sessionTemplate sessiontemplate.SessionTemplate) (SessionRun, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return SessionRun{}, err
	}

	var sessionRun SessionRun = SessionRun{
		id:          id,
		activeIndex: 0,
		blocks:      sessionTemplate.GetBlocks(),
		phase:       Idle,
	}
	return sessionRun, nil
}

func (s *SessionRun) Start() error {
	if s.phase != Idle {
		return NewErrInvalidPhaseTransfer(s.phase, Running)
	}
	s.phase = Running
	s.blockStartTime = time.Now()
	return nil
}

func (s *SessionRun) Pause() error {
	phase := s.GetState().Phase
	if err := checkStateTransferMatrix(phase, Paused); err != nil {
		return err
	}
	s.phase = Paused
	s.pauseStartTime = time.Now()
	return nil
}

func (s *SessionRun) Resume() error {
	if s.phase != Paused {
		return ErrSessionNotPaused
	}
	s.phase = Running
	s.stats.totalPauseTime += time.Since(s.pauseStartTime)
	s.blockStartTime = s.blockStartTime.Add(time.Since(s.pauseStartTime))
	s.pauseStartTime = time.Time{}
	return nil
}

func (s *SessionRun) GetState() SessionState {
	if s.phase == Idle || s.phase == Ended {
		return SessionState{
			Phase: s.phase,
		}
	}

	activeBlock := s.blocks[s.activeIndex]
	phase := Running

	now := time.Now()

	if !s.pauseStartTime.IsZero() {
		now = s.pauseStartTime
	}

	displayTime := activeBlock.GetDuration() - now.Sub(s.blockStartTime)

	if displayTime <= 0 && displayTime > -5*time.Second {
		phase = AwaitingConfirmation
		displayTime = 5*time.Second + displayTime
	} else if displayTime <= -5*time.Second {
		phase = Overtime
		displayTime = -displayTime - 5*time.Second
	}

	if !s.pauseStartTime.IsZero() {
		phase = Paused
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
	if s.phase == Ended {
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
	if s.phase == Ended {
		return sessiontemplate.Block{}, ErrSessionEnded
	}
	return s.blocks[s.activeIndex], nil
}

func (s *SessionRun) advanceBlocks() {
	if s.isLastBlock() {
		s.phase = Ended
		return
	}
	s.activeIndex++
	s.blockStartTime = time.Now()
}

func (s *SessionRun) isLastBlock() bool {
	return s.activeIndex >= len(s.blocks)-1
}

func (s *SessionRun) IsEnded() bool {
	return s.phase == Ended
}

func (s *SessionRun) GetStats() SessionStatistics {
	return s.stats
}
