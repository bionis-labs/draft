package desktop

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type dimLog struct{ veils, raises []bool }

func newTestDimmer() (*dimmer, *dimLog) {
	log := &dimLog{}
	d := &dimmer{
		veil:  func(on bool) { log.veils = append(log.veils, on) },
		raise: func(on bool) { log.raises = append(log.raises, on) },
	}
	return d, log
}

func TestLeavingFadesTheVeilWhileThePanelStaysRaised(t *testing.T) {
	d, log := newTestDimmer()
	d.wanted, d.visible = true, true
	d.apply()
	require.Equal(t, []bool{true}, log.veils)
	require.Equal(t, []bool{true}, log.raises)

	d.leaving = true
	d.apply()
	require.Equal(t, []bool{true, false}, log.veils)
	require.Equal(t, []bool{true}, log.raises)

	d.visible, d.leaving = false, false
	d.apply()
	require.Equal(t, []bool{true, false}, log.veils)
	require.Equal(t, []bool{true, false}, log.raises)
}

func TestShowingAgainBringsTheVeilBack(t *testing.T) {
	d, log := newTestDimmer()
	d.wanted, d.visible, d.leaving = true, true, true
	d.apply()
	require.Empty(t, log.veils)
	d.leaving = false
	d.apply()
	require.Equal(t, []bool{true}, log.veils)
}
