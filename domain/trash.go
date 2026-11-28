package domain

import "time"

const TrashRetention = 30 * 24 * time.Hour

type TrashedPage struct {
	page Page
	at   time.Time
}

func Trash(page Page, at time.Time) TrashedPage { return TrashedPage{page: page, at: at} }

func (t TrashedPage) Page() Page { return t.page }

func (t TrashedPage) At() time.Time { return t.at }

func (t TrashedPage) ExpiresAt() time.Time { return t.at.Add(TrashRetention) }

func (t TrashedPage) IsExpired(now time.Time) bool { return !now.Before(t.ExpiresAt()) }

func (t TrashedPage) DaysLeft(now time.Time) int {
	left := t.ExpiresAt().Sub(now)
	if left <= 0 {
		return 0
	}
	return int((left + 24*time.Hour - 1) / (24 * time.Hour))
}
