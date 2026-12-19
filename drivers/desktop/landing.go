package desktop

import "time"

const landSettle = 250 * time.Millisecond

type spaceState struct {
	OnActiveSpace bool
	Visible       bool
	Behavior      uint64
	Level         int64
}

type spaceProbe interface {
	state() spaceState
	pull()
}

func (p *panel) checkLanded(ticket int32, pulled bool) {
	time.AfterFunc(landSettle, func() {
		if p.leave.Load() != ticket {
			return
		}
		now := p.spaces.state()
		if now.OnActiveSpace {
			if pulled {
				p.logger.Info("panel pulled onto the active space")
			}
			return
		}
		p.logger.Warn("panel shown but not on the active space", "behavior", now.Behavior, "level", now.Level, "visible", now.Visible, "pulled", pulled)
		if pulled {
			return
		}
		p.spaces.pull()
		p.checkLanded(ticket, true)
	})
}
