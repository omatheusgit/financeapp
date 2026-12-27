package achievements

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// startKey marks that what was earned before the first list was recorded as seen.
const startKey = "start"

// maxSeenKeys bounds one mark_seen request.
const maxSeenKeys = 500

var seenKey = regexp.MustCompile(`^(purchase:[0-9]{1,19}|(saving|inBlack|withinLimits|billsOnTime|reserve):[0-9]{1,2})$`)

// Seen is one achievement already announced.
type Seen struct {
	Uid             int64  `xorm:"PK"`
	AchievementKey  string `xorm:"VARCHAR(32) PK"`
	CreatedUnixTime int64
}

// TableName returns the database table name.
func (Seen) TableName() string { return "finance_achievement_seen" }

// SeenStore keeps what was announced.
type SeenStore interface {
	ListSeen(ctx context.Context, uid int64) ([]string, error)
	// AddSeen stores the key unless it already exists; it reports whether it did.
	AddSeen(ctx context.Context, seen *Seen) (bool, error)
}

// announceable returns the keys of what is earned and may be announced. Reached goals are left
// out: they are celebrated when the money is put in.
func announceable(result *Result) []string {
	var keys []string

	for _, p := range result.Purchases {
		keys = append(keys, "purchase:"+strconv.FormatInt(p.PlanId, 10))
	}
	for _, s := range result.Streaks {
		if s.EarnedMark > 0 {
			keys = append(keys, s.Kind+":"+strconv.Itoa(s.EarnedMark))
		}
	}
	if result.Reserve.EarnedMark > 0 {
		keys = append(keys, KindReserve+":"+strconv.Itoa(result.Reserve.EarnedMark))
	}

	return keys
}

// flagUnseen fills result.Unseen. On the first run everything earned is recorded as seen.
func (s *Service) flagUnseen(ctx context.Context, uid int64, now time.Time, result *Result) error {
	result.Unseen = []string{}

	list, err := s.Seen.ListSeen(ctx, uid)
	if err != nil {
		return err
	}

	started := false
	seen := map[string]bool{}
	highest := map[string]int{}

	for _, key := range list {
		if key == startKey {
			started = true
			continue
		}

		seen[key] = true

		// A streak computed again may come out lower than the one already announced.
		if kind, mark, ok := strings.Cut(key, ":"); ok && kind != "purchase" {
			if n, err := strconv.Atoi(mark); err == nil && n > highest[kind] {
				highest[kind] = n
			}
		}
	}

	if !started {
		// The start goes last: a failure on the way runs the first run again.
		for _, key := range append(announceable(result), startKey) {
			added, err := s.Seen.AddSeen(ctx, &Seen{Uid: uid, AchievementKey: key, CreatedUnixTime: now.Unix()})
			if err != nil {
				return err
			}
			if added {
				result.seeded++
			}
		}

		return nil
	}

	for _, key := range announceable(result) {
		kind, mark, _ := strings.Cut(key, ":")
		if seen[key] {
			continue
		}
		if n, err := strconv.Atoi(mark); err == nil && kind != "purchase" && n <= highest[kind] {
			continue
		}
		result.Unseen = append(result.Unseen, key)
	}

	return nil
}

// MarkSeen records the keys and returns those that were not recorded before, so that of two
// devices only one announces each. Unknown-looking keys are ignored.
func (s *Service) MarkSeen(ctx context.Context, uid int64, keys []string, now time.Time) ([]string, error) {
	marked := []string{}

	if len(keys) > maxSeenKeys {
		keys = keys[:maxSeenKeys]
	}

	for _, key := range keys {
		if !seenKey.MatchString(key) {
			continue
		}

		added, err := s.Seen.AddSeen(ctx, &Seen{Uid: uid, AchievementKey: key, CreatedUnixTime: now.Unix()})
		if err != nil {
			return nil, err
		}
		if added {
			marked = append(marked, key)
		}
	}

	return marked, nil
}
