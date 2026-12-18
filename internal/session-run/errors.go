package sessionrun

import (
	"errors"
	"fmt"
	"slices"
)

var (
	ErrInvalidPhaseTransfer = errors.New("invalid state transfer prevented")
	ErrSessionNotPaused     = errors.New("resuming session is only allowed in paused phase")
	ErrSessionEnded         = errors.New("session already ended")
)

var allowedPhaseTransfersMatrix = map[SessionPhase][]SessionPhase{
	Idle:                 {Running},
	Running:              {Paused, Ended, AwaitingConfirmation},
	AwaitingConfirmation: {Running, Overtime, Ended},
	Overtime:             {Running, Ended, Paused},
	Paused:               {Running, Overtime},
	Ended:                {},
}

func checkStateTransferMatrix(from, to SessionPhase) error {
	allowed := allowedPhaseTransfersMatrix[from]
	if slices.Contains(allowed, to) {
		return nil
	}
	return NewErrInvalidPhaseTransfer(from, to)
}

func NewErrInvalidPhaseTransfer(from, to SessionPhase) error {
	return fmt.Errorf("%w: from %v to %v",
		ErrInvalidPhaseTransfer, from, to)
}
