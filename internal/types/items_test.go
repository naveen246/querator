package types_test

import (
	"testing"

	"github.com/kapetan-io/querator/internal/types"
	"github.com/kapetan-io/tackle/clock"
	"github.com/stretchr/testify/require"
)

func TestItemIsExpired(t *testing.T) {
	now := clock.Now().UTC()

	for _, tc := range []struct {
		name           string
		expireDeadline clock.Time
		want           bool
	}{
		{name: "noDeadline"},
		{name: "futureDeadline", expireDeadline: now.Add(clock.Minute)},
		{name: "deadlineNow", expireDeadline: now, want: true},
		{name: "pastDeadline", expireDeadline: now.Add(-clock.Minute), want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := &types.Item{ExpireDeadline: tc.expireDeadline}
			require.Equal(t, tc.want, item.IsExpired(now))
		})
	}
}
