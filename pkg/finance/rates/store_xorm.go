package rates

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// XormStore keeps rates in the base database. Rates are not user data: they live in the first
// user data store (the only one in a single-database setup).
type XormStore struct{}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

func db() datastore.Database {
	return datastore.Container.UserDataStore.Choose(0)
}

// Latest implements Store.
func (XormStore) Latest(ctx context.Context, series int) (*Rate, error) {
	r := &Rate{}
	found, err := db().NewSession(coreContext(ctx)).Where("series=?", series).OrderBy("rate_date DESC").Get(r)
	if err != nil || !found {
		return nil, err
	}

	return r, nil
}

// Between implements Store.
func (XormStore) Between(ctx context.Context, series int, from, to string) ([]Rate, error) {
	var rates []Rate
	err := db().NewSession(coreContext(ctx)).Where("series=? AND rate_date>=? AND rate_date<=?", series, from, to).OrderBy("rate_date").Find(&rates)
	return rates, err
}

// Save implements Store. Existing dates are left as they are, so saving the same rates twice
// changes nothing (the primary key is series + date).
func (XormStore) Save(ctx context.Context, rates []Rate) (int, error) {
	if len(rates) == 0 {
		return 0, nil
	}

	saved := 0
	err := db().DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		for i := range rates {
			exists, err := sess.Where("series=? AND rate_date=?", rates[i].Series, rates[i].RateDate).Exist(&Rate{})
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			if _, err := sess.Insert(&rates[i]); err != nil {
				return err
			}
			saved++
		}
		return nil
	})

	return saved, err
}
