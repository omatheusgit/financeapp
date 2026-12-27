package tour

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// XormStore stores the state in the base's user data database.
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

// Get implements Store.
func (XormStore) Get(ctx context.Context, uid int64) (*State, error) {
	state := &State{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Get(state)
	if err != nil || !found {
		return nil, err
	}

	return state, nil
}

// Save implements Store.
func (s XormStore) Save(ctx context.Context, state *State) error {
	update := func() (int64, error) {
		return userDB(state.Uid).NewSession(coreContext(ctx)).
			Where("uid=?", state.Uid).Cols("outcome", "tour_version", "mode", "seen_pages", "updated_unix_time").Update(state)
	}

	if affected, err := update(); err != nil || affected > 0 {
		return err
	}

	_, err := userDB(state.Uid).NewSession(coreContext(ctx)).Insert(state)
	if err == nil {
		return nil
	}

	// The other device may have inserted the row in between.
	if affected, updateErr := update(); updateErr == nil && affected > 0 {
		return nil
	}

	return err
}
