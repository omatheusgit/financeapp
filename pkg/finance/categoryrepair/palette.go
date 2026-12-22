package categoryrepair

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PaletteName is the marker of the one-time move of stored category colors to the 3-tone palette.
const PaletteName = "category-palette-2026-12"

const (
	petrol = "0b7a8f"
	slate  = "3d5a6c"
	amber  = "f2b134"
)

// The colors the app itself gave to categories before the palette (old picker, old presets and
// the first test data load), each with its closest tone. Any other color is left alone.
var oldColors = map[string]string{
	"000000": slate, "607d8b": slate, "546e7a": slate, "455a64": slate, "757575": slate,
	"673ab7": slate, "9c27b0": slate, "8e24aa": slate, "3949ab": slate, "8d6e63": slate, "6d4c41": slate,
	"ff3b30": slate, "e53935": slate, "ff2d55": slate, "c2185b": slate, "d81b60": slate, "f06292": slate,
	"ff6b22": amber, "e67e22": amber, "ff9500": amber, "ffcc00": amber, "fbc02d": amber, "cddc39": amber,
	"009688": petrol, "00897b": petrol, "00796b": petrol, "4cd964": petrol, "43a047": petrol,
	"2e7d32": petrol, "388e3c": petrol, "5ac8fa": petrol, "2196f3": petrol, "1e88e5": petrol,
}

// RecolorRun moves the old category colors to the palette and records the marker, in one
// transaction. A category with a preset name takes the preset color, like a new user gets.
func RecolorRun(ctx context.Context, db *sql.DB, now time.Time) (int, error) {
	return once(ctx, db, PaletteName, now, func(tx *sql.Tx, all map[int64]*category) (int, error) {
		changed := 0

		for _, c := range all {
			next, old := oldColors[c.style.color]
			if !old {
				continue
			}

			if preset, ok := lookup(presets[c.kind], c.name); ok {
				next = preset.color
			}

			if _, err := tx.ExecContext(ctx, "UPDATE transaction_category SET color = $1, updated_unix_time = $2 WHERE category_id = $3", next, now.Unix(), c.id); err != nil {
				return 0, fmt.Errorf("category palette: %w", err)
			}

			changed++
		}

		return changed, nil
	})
}
