package achievements

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakeSeen map[string]bool

func (f fakeSeen) ListSeen(context.Context, int64) ([]string, error) {
	var keys []string
	for key := range f {
		keys = append(keys, key)
	}
	return keys, nil
}

func (f fakeSeen) AddSeen(_ context.Context, seen *Seen) (bool, error) {
	added := !f[seen.AchievementKey]
	f[seen.AchievementKey] = true
	return added, nil
}

func earned(savingMark, reserveMark int, plans ...int64) *Result {
	result := &Result{Streaks: []Streak{{Kind: KindSaving, EarnedMark: savingMark}}, Reserve: Reserve{EarnedMark: reserveMark},
		Goals: []Goal{{GoalId: 9}}}
	for _, id := range plans {
		result.Purchases = append(result.Purchases, Purchase{PlanId: id})
	}
	return result
}

func TestUnseenAchievements(t *testing.T) {
	cases := []struct {
		name   string
		seen   []string
		result *Result
		unseen []string
	}{
		{"first run is silent", nil, earned(6, 1, 1), []string{}},
		{"a new purchase", []string{"start", "purchase:1"}, earned(0, 0, 1, 2), []string{"purchase:2"}},
		{"a higher mark", []string{"start", "saving:3"}, earned(6, 0), []string{"saving:6"}},
		{"a lower mark than announced", []string{"start", "saving:6"}, earned(3, 0), []string{}},
		{"goals are never flagged", []string{"start"}, earned(0, 3), []string{"reserve:3"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := fakeSeen{}
			for _, key := range c.seen {
				store[key] = true
			}
			service := &Service{Seen: store}

			assert.NoError(t, service.flagUnseen(context.Background(), 1, time.Unix(1000, 0), c.result))
			assert.Equal(t, c.unseen, c.result.Unseen)
			assert.True(t, store[startKey])
		})
	}
}

func TestMarkSeenOnlyOnce(t *testing.T) {
	service := &Service{Seen: fakeSeen{}}
	keys := []string{"purchase:1", "saving:3", "start", "goal:1", "x"}

	first, err := service.MarkSeen(context.Background(), 1, keys, time.Unix(1000, 0))
	assert.NoError(t, err)
	assert.True(t, slices.Equal([]string{"purchase:1", "saving:3"}, first))

	again, err := service.MarkSeen(context.Background(), 1, keys, time.Unix(2000, 0))
	assert.NoError(t, err)
	assert.Empty(t, again)
}
