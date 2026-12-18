package sessionrun

import (
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestGetRemainingTime(t *testing.T) {
	tests := []struct {
		name     string
		scenario func(s *SessionRun, d time.Duration)
		want     func(d time.Duration) time.Duration
	}{
		{
			name: "after elapsed time",
			scenario: func(s *SessionRun, d time.Duration) {
				time.Sleep(d / 2)
			},
			want: func(d time.Duration) time.Duration {
				return d - d/2
			},
		},
		{
			name: "during pause",
			scenario: func(s *SessionRun, d time.Duration) {
				time.Sleep(d / 2)
				s.Pause()
				time.Sleep(d / 2)
			},
			want: func(d time.Duration) time.Duration {
				return d - d/2
			},
		},
		{
			name: "after resume",
			scenario: func(s *SessionRun, d time.Duration) {
				time.Sleep(d / 2)
				s.Pause()
				time.Sleep(d / 2)
				s.Resume()
				time.Sleep(d / 4)
			},
			want: func(d time.Duration) time.Duration {
				return d - d/2 - d/4
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				session, template := initializeSession(t)
				duration := template.GetBlocks()[0].GetDuration()

				session.Start()

				tt.scenario(&session, duration)

				got, err := session.GetRemainingTime()
				if err != nil {
					t.Fatal(err)
				}

				want := tt.want(duration)

				if got != want {
					t.Errorf("got %v, want %v", got, want)
				}
			})
		})
	}
}

func TestConfirmBlock_ResetsRemainingTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session, template := initializeSession(t)
		duration := template.GetBlocks()[0].GetDuration()

		session.Start()

		time.Sleep(duration)

		// User confirms the block
		if err := session.ConfirmBlock(); err != nil {
			t.Fatal(err)
		}

		block, err := session.GetActiveBlock()
		if err != nil {
			t.Fatal(err)
		}

		expectedBlock := template.GetBlocks()[1]
		if block != expectedBlock {
			t.Errorf("block wasn't confirmed, block %v, expectedBlock %v", block, expectedBlock)
		}

		got, err := session.GetRemainingTime()
		if err != nil {
			t.Fatal(err)
		}
		want := expectedBlock.GetDuration()
		if got != want {
			t.Errorf("GetRemainingTime()=%v, want %v", got, want)
		}
	})
}

func TestGetState(t *testing.T) {
	tests := []struct {
		name        string
		elapsed     func(d time.Duration) time.Duration
		displayTime func(d time.Duration) time.Duration
		phase       SessionPhase
		canSkip     bool
		canConfirm  bool
		canPause    bool
	}{
		{
			name: "running",
			elapsed: func(d time.Duration) time.Duration {
				return 0
			},
			displayTime: func(d time.Duration) time.Duration {
				return d
			},
			phase:    Running,
			canSkip:  true,
			canPause: true,
		},
		{
			name: "awaiting confirmation",
			elapsed: func(d time.Duration) time.Duration {
				return d
			},
			displayTime: func(d time.Duration) time.Duration {
				return 5 * time.Second
			},
			phase:      AwaitingConfirmation,
			canConfirm: true,
		},
		{
			name: "awaiting confirmation countdown",
			elapsed: func(d time.Duration) time.Duration {
				return d + 2*time.Second
			},
			displayTime: func(d time.Duration) time.Duration {
				return 3 * time.Second
			},
			phase:      AwaitingConfirmation,
			canConfirm: true,
		},
		{
			name: "overtime starts",
			elapsed: func(d time.Duration) time.Duration {
				return d + 5*time.Second
			},
			displayTime: func(d time.Duration) time.Duration {
				return 0
			},
			phase:      Overtime,
			canConfirm: true,
			canPause:   true,
		},
		{
			name: "overtime increases",
			elapsed: func(d time.Duration) time.Duration {
				return d + 10*time.Second
			},
			displayTime: func(d time.Duration) time.Duration {
				return 5 * time.Second
			},
			phase:      Overtime,
			canConfirm: true,
			canPause:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				session, template := initializeSession(t)

				block := template.GetBlocks()[0]
				duration := block.GetDuration()

				session.Start()
				time.Sleep(tt.elapsed(duration))

				want := SessionState{
					ActiveBlock: block,
					DisplayTime: tt.displayTime(duration),
					Phase:       tt.phase,
					CanSkip:     tt.canSkip,
					CanConfirm:  tt.canConfirm,
					CanPause:    tt.canPause,
				}

				got := session.GetState()

				if !reflect.DeepEqual(got, want) {
					t.Errorf(
						"GetState() = %+v, want %+v",
						got, want,
					)
				}
			})
		})
	}
}

func TestGetState_PauseDuringRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session, template := initializeSession(t)

		block := template.GetBlocks()[0]
		duration := block.GetDuration()

		session.Start()

		time.Sleep(duration / 2)

		session.Pause()

		time.Sleep(duration / 2)

		want := SessionState{
			ActiveBlock: block,
			DisplayTime: duration / 2,
			Phase:       Paused,
			CanSkip:     false,
			CanConfirm:  false,
			CanPause:    false,
		}

		got := session.GetState()

		if !reflect.DeepEqual(got, want) {
			t.Errorf(
				"GetState() = %+v, want %+v",
				got, want,
			)
		}
	})
}

func TestGetState_ResumeAfterPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session, template := initializeSession(t)

		block := template.GetBlocks()[0]
		duration := block.GetDuration()

		session.Start()

		time.Sleep(duration / 2)

		session.Pause()

		time.Sleep(duration / 2)

		session.Resume()

		time.Sleep(duration / 3)

		want := SessionState{
			ActiveBlock: block,
			DisplayTime: duration/2 - duration/3,
			Phase:       Running,
			CanSkip:     true,
			CanConfirm:  false,
			CanPause:    true,
		}

		got := session.GetState()

		if !reflect.DeepEqual(got, want) {
			t.Errorf(
				"GetState() = %+v, want %+v",
				got, want,
			)
		}
	})
}
