package desktop

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeSpaces struct {
	onActive atomic.Bool
	pulls    atomic.Int32
	pullFix  bool
}

func (f *fakeSpaces) state() spaceState { return spaceState{OnActiveSpace: f.onActive.Load()} }

func (f *fakeSpaces) pull() {
	f.pulls.Add(1)
	if f.pullFix {
		f.onActive.Store(true)
	}
}

type safeLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *safeLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *safeLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func landingPanel(probe *fakeSpaces) (*panel, *safeLog) {
	out := &safeLog{}
	logger := slog.New(slog.NewTextHandler(out, nil))
	return &panel{logger: logger, spaces: probe}, out
}

func settle() { time.Sleep(3 * landSettle) }

func TestAPanelOnTheActiveSpaceIsLeftAlone(t *testing.T) {
	probe := &fakeSpaces{}
	probe.onActive.Store(true)
	p, out := landingPanel(probe)

	p.checkLanded(p.leave.Add(1), false)
	settle()

	require.Zero(t, probe.pulls.Load())
	require.Empty(t, out.String())
}

func TestAPanelOnAnotherSpaceIsPulledOnceAndTheRecoveryIsLogged(t *testing.T) {
	probe := &fakeSpaces{pullFix: true}
	p, out := landingPanel(probe)

	p.checkLanded(p.leave.Add(1), false)
	settle()

	require.EqualValues(t, 1, probe.pulls.Load())
	require.Contains(t, out.String(), "panel shown but not on the active space")
	require.Contains(t, out.String(), "panel pulled onto the active space")
}

func TestAPanelThatStaysOnAnotherSpaceIsPulledOnlyOnce(t *testing.T) {
	probe := &fakeSpaces{}
	p, out := landingPanel(probe)

	p.checkLanded(p.leave.Add(1), false)
	settle()
	settle()

	require.EqualValues(t, 1, probe.pulls.Load())
	require.Equal(t, 2, strings.Count(out.String(), "not on the active space"))
}

func TestAPanelHiddenBeforeTheCheckIsNotPulled(t *testing.T) {
	probe := &fakeSpaces{}
	p, _ := landingPanel(probe)

	p.checkLanded(p.leave.Add(1), false)
	p.leave.Add(1)
	settle()

	require.Zero(t, probe.pulls.Load())
}
