package reserve

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// The steps of ADR-0041, used while the owner did not change them, and the bounds of the settings.
const (
	DefaultGreenMonths = 6
	DefaultFullMonths  = 12
	MaxMonths          = 60
	// MaxMonthlyCost is 100 billion in centavos.
	MaxMonthlyCost int64 = 10_000_000_000_000
)

// ErrInvalidSettings is returned for a cost or steps out of bounds.
var ErrInvalidSettings = errors.New("reserve: invalid settings")

// Settings is what the owner set for the reserve.
type Settings struct {
	// MonthlyCost is the confirmed cost in centavos; 0 means not set and the average is used.
	MonthlyCost int64 `json:"monthlyCost"`
	// GreenMonths is when investing part may start; FullMonths is the complete reserve.
	GreenMonths int `json:"greenMonths"`
	FullMonths  int `json:"fullMonths"`
}

func defaultSettings() Settings {
	return Settings{GreenMonths: DefaultGreenMonths, FullMonths: DefaultFullMonths}
}

// Validate checks the bounds: months from 1 to 60, the green step not after the full one.
func (s Settings) Validate() error {
	if s.MonthlyCost < 0 || s.MonthlyCost > MaxMonthlyCost ||
		s.GreenMonths < 1 || s.FullMonths > MaxMonths || s.GreenMonths > s.FullMonths {
		return ErrInvalidSettings
	}

	return nil
}

// SettingsStore keeps the settings of each user.
type SettingsStore interface {
	// Settings returns the defaults for a user who never saved.
	Settings(ctx context.Context, uid int64) (Settings, error)
	SaveSettings(ctx context.Context, uid int64, settings Settings) error
}

type settingsRow struct {
	Uid             int64 `xorm:"PK"`
	MonthlyCost     int64
	GreenMonths     int
	FullMonths      int
	UpdatedUnixTime int64
}

// TableName returns the database table name.
func (settingsRow) TableName() string { return "finance_reserve_settings" }

// XormStore keeps the settings in the base's user data database.
type XormStore struct{}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// Settings implements SettingsStore.
func (XormStore) Settings(ctx context.Context, uid int64) (Settings, error) {
	row := &settingsRow{}
	found, err := datastore.Container.UserDataStore.Choose(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Get(row)
	if err != nil || !found {
		return defaultSettings(), err
	}

	return Settings{MonthlyCost: row.MonthlyCost, GreenMonths: row.GreenMonths, FullMonths: row.FullMonths}, nil
}

// SaveSettings implements SettingsStore.
func (XormStore) SaveSettings(ctx context.Context, uid int64, settings Settings) error {
	return datastore.Container.UserDataStore.Choose(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Exec("DELETE FROM finance_reserve_settings WHERE uid=?", uid); err != nil {
			return err
		}

		_, err := sess.Insert(&settingsRow{Uid: uid, MonthlyCost: settings.MonthlyCost,
			GreenMonths: settings.GreenMonths, FullMonths: settings.FullMonths, UpdatedUnixTime: time.Now().Unix()})
		return err
	})
}
