package system_test

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/system"
)

func TestIDs_AreValidPageIDsThatSortByCreationOrder(t *testing.T) {
	ids := system.IDs{}
	generated := make([]string, 0, 50)
	for range 50 {
		raw := ids.NewID()
		_, err := domain.ParsePageID(raw)
		require.NoError(t, err)
		generated = append(generated, raw)
	}
	require.True(t, sort.StringsAreSorted(generated))
}

func TestNow_IsTheWallClock(t *testing.T) {
	require.WithinDuration(t, time.Now(), system.Now(), time.Second)
}
