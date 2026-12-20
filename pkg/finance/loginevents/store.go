package loginevents

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// Store persists login events. Every method is scoped to one user.
type Store interface {
	// Recent returns the newest events of the user, newest first, at most limit rows.
	Recent(ctx context.Context, uid int64, limit int) ([]*Event, error)
	Insert(ctx context.Context, event *Event) error
	// Acknowledge marks one event (eventId set) or every event (eventId empty) of the user as seen.
	Acknowledge(ctx context.Context, uid int64, eventId string) error
}

// XormStore keeps events in the base's user data database.
type XormStore struct{}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

func userDB(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

// Recent implements Store.
func (XormStore) Recent(ctx context.Context, uid int64, limit int) ([]*Event, error) {
	var events []*Event
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).OrderBy("created_unix_time DESC, event_id DESC").Limit(limit).Find(&events)
	return events, err
}

// Insert implements Store.
func (XormStore) Insert(ctx context.Context, event *Event) error {
	_, err := userDB(event.Uid).NewSession(coreContext(ctx)).Insert(event)
	return err
}

// Acknowledge implements Store.
func (XormStore) Acknowledge(ctx context.Context, uid int64, eventId string) error {
	sess := userDB(uid).NewSession(coreContext(ctx)).Cols("acknowledged").Where("uid=? AND acknowledged=?", uid, false)
	if eventId != "" {
		sess = sess.And("event_id=?", eventId)
	}

	_, err := sess.Update(&Event{Acknowledged: true})
	return err
}
