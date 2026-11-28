package system

import (
	"time"
	"uuid"
)

func Now() time.Time { return time.Now() }

type IDs struct{}

func (IDs) NewID() string { return uuid.NewV7().String() }
