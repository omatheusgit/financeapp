package loginevents

import (
	"context"
	"errors"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// Service records logins and lists them.
type Service struct {
	Store Store
	Now   func() time.Time
	NewId func() (string, error)
}

// Default is the service used by the handlers.
var Default = &Service{Store: XormStore{}, Now: time.Now, NewId: newId}

func newId() (string, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return "", errs.ErrSystemIsBusy
	}

	return strconv.FormatInt(id, 10), nil
}

// Record stores one login and decides whether it is from a new device. The first login of a user is
// never new.
func (s *Service) Record(ctx context.Context, uid, tokenId int64, clientIp, userAgent string) (*Event, error) {
	if uid < 1 {
		return nil, errors.New("invalid uid")
	}

	// Detection and storage use the same truncated values, so a long user agent cannot alert on every login.
	clientIp = truncate(clientIp, maxClientIpBytes)
	userAgent = truncate(userAgent, maxUserAgentBytes)

	previous, err := s.Store.Recent(ctx, uid, HistorySize)
	if err != nil {
		return nil, err
	}

	id, err := s.NewId()
	if err != nil {
		return nil, err
	}

	event := &Event{
		EventId:         id,
		Uid:             uid,
		TokenId:         tokenId,
		ClientIp:        clientIp,
		UserAgent:       userAgent,
		IsNewDevice:     IsNewDevice(previous, clientIp, userAgent),
		CreatedUnixTime: s.Now().Unix(),
	}

	if err := s.Store.Insert(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

// List returns the latest events of the user with readable device names.
func (s *Service) List(ctx context.Context, uid int64) ([]*View, error) {
	events, err := s.Store.Recent(ctx, uid, ListSize)
	if err != nil {
		return nil, err
	}

	views := make([]*View, 0, len(events))
	for _, e := range events {
		views = append(views, &View{Event: *e, Device: DeviceFamily(e.UserAgent)})
	}

	return views, nil
}

// Acknowledge marks one event (or all when eventId is empty) of the user as seen.
func (s *Service) Acknowledge(ctx context.Context, uid int64, eventId string) error {
	return s.Store.Acknowledge(ctx, uid, eventId)
}

const (
	maxClientIpBytes  = 64
	maxUserAgentBytes = 255
)

// truncate cuts s to at most max bytes without splitting a UTF-8 rune.
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}

	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}

	return s[:cut]
}
