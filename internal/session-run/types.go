package sessionrun

import (
	sessiontemplate "pomodoro/internal/session-template"
	"time"

	"github.com/google/uuid"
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
	phase          SessionPhase
}

type SessionPhase string

const (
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
