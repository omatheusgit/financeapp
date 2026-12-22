package loginevents

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

const (
	uaChromeWin  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
	uaChromeWin2 = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	uaSafariIos  = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Version/17.0 Mobile/15E148 Safari/604.1"
)

type memStore struct{ events []*Event }

func (m *memStore) Recent(_ context.Context, uid int64, limit int) ([]*Event, error) {
	var out []*Event
	for i := len(m.events) - 1; i >= 0 && len(out) < limit; i-- {
		if m.events[i].Uid == uid {
			out = append(out, m.events[i])
		}
	}
	return out, nil
}
func (m *memStore) Insert(_ context.Context, e *Event) error {
	m.events = append(m.events, e)
	return nil
}
func (m *memStore) Acknowledge(_ context.Context, uid int64, id string) error {
	for _, e := range m.events {
		if e.Uid == uid && (id == "" || e.EventId == id) {
			e.Acknowledged = true
		}
	}
	return nil
}

func newService(store Store) *Service {
	n := 0
	return &Service{Store: store, Now: func() time.Time { return time.Unix(1800000000, 0) },
		NewId: func() (string, error) { n++; return strconv.Itoa(n), nil }}
}

func TestDetection(t *testing.T) {
	cases := []struct {
		name   string
		logins [][2]string // ip, ua
		want   []bool
	}{
		{"first login is never new", [][2]string{{"203.0.113.10", uaChromeWin}}, []bool{false}},
		{"same device, same /24, other browser version", [][2]string{{"203.0.113.10", uaChromeWin}, {"203.0.113.99", uaChromeWin2}}, []bool{false, false}},
		{"new IPv4 prefix alerts", [][2]string{{"203.0.113.10", uaChromeWin}, {"198.51.100.7", uaChromeWin}}, []bool{false, true}},
		{"new device family alerts", [][2]string{{"203.0.113.10", uaChromeWin}, {"203.0.113.10", uaSafariIos}}, []bool{false, true}},
		{"known older device is not new", [][2]string{{"203.0.113.10", uaChromeWin}, {"198.51.100.7", uaSafariIos}, {"203.0.113.20", uaChromeWin}}, []bool{false, true, false}},
		{"IPv6 same /64", [][2]string{{"2001:db8:1:2::1", uaChromeWin}, {"2001:db8:1:2:ffff::9", uaChromeWin}}, []bool{false, false}},
		{"IPv6 other /64 alerts", [][2]string{{"2001:db8:1:2::1", uaChromeWin}, {"2001:db8:1:3::1", uaChromeWin}}, []bool{false, true}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newService(&memStore{})
			for i, l := range tc.logins {
				e, err := svc.Record(context.Background(), 1, int64(i+1), l[0], l[1])
				if err != nil {
					t.Fatal(err)
				}
				if e.IsNewDevice != tc.want[i] {
					t.Fatalf("login %d: IsNewDevice = %v, want %v", i, e.IsNewDevice, tc.want[i])
				}
			}
		})
	}
}

func TestDetectionIsPerUser(t *testing.T) {
	svc := newService(&memStore{})
	ctx := context.Background()
	if _, err := svc.Record(ctx, 1, 1, "203.0.113.10", uaChromeWin); err != nil {
		t.Fatal(err)
	}
	// First login of user 2 from another place: not an alert, even though user 1 has history.
	e, err := svc.Record(ctx, 2, 2, "198.51.100.7", uaSafariIos)
	if err != nil {
		t.Fatal(err)
	}
	if e.IsNewDevice {
		t.Fatal("first login of another user must not alert")
	}
}

func startDB(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = loginevents-tests-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "ezbookkeeping.db"), dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	if err := os.WriteFile(confPath, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	config, err := settings.LoadConfiguration(confPath)
	if err != nil {
		t.Fatal(err)
	}
	settings.SetCurrentConfig(config)
	if err := datastore.InitializeDataStore(config); err != nil {
		t.Fatal(err)
	}
	if err := uuid.InitializeUuidGenerator(config); err != nil {
		t.Fatal(err)
	}
	if _, err := migrations.RunAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
	})
}

// The list and acknowledge operations are scoped to one user, against the real migration.
func TestStoreIsPerUser(t *testing.T) {
	startDB(t)
	ctx := core.NewNullContext()
	svc := &Service{Store: XormStore{}, Now: time.Now, NewId: newId}

	if _, err := svc.Record(ctx, 1, 10, "203.0.113.10", uaChromeWin); err != nil {
		t.Fatal(err)
	}
	e1, err := svc.Record(ctx, 1, 11, "198.51.100.7", uaSafariIos)
	if err != nil || !e1.IsNewDevice {
		t.Fatalf("expected new device for user 1: %v %v", e1, err)
	}
	if _, err := svc.Record(ctx, 2, 20, "203.0.113.10", uaChromeWin); err != nil {
		t.Fatal(err)
	}

	list1, err := svc.List(ctx, 1)
	if err != nil || len(list1) != 2 {
		t.Fatalf("user 1 list = %d, %v", len(list1), err)
	}
	if list1[0].Device != "Safari em iOS" {
		t.Fatalf("device = %q", list1[0].Device)
	}
	list2, _ := svc.List(ctx, 2)
	if len(list2) != 1 || list2[0].Uid != 2 {
		t.Fatalf("user 2 list = %v", list2)
	}

	// User 2 cannot acknowledge user 1's event.
	if err := svc.Acknowledge(ctx, 2, e1.EventId); err != nil {
		t.Fatal(err)
	}
	list1, _ = svc.List(ctx, 1)
	if list1[0].Acknowledged {
		t.Fatal("event of user 1 acknowledged by user 2")
	}
	if err := svc.Acknowledge(ctx, 1, e1.EventId); err != nil {
		t.Fatal(err)
	}
	list1, _ = svc.List(ctx, 1)
	if !list1[0].Acknowledged {
		t.Fatal("event not acknowledged")
	}
}

func TestListLimit(t *testing.T) {
	svc := newService(&memStore{})
	for i := 0; i < ListSize+5; i++ {
		if _, err := svc.Record(context.Background(), 1, int64(i), "203.0.113.10", uaChromeWin); err != nil {
			t.Fatal(err)
		}
	}
	l, _ := svc.List(context.Background(), 1)
	if len(l) != ListSize {
		t.Fatalf("len = %d", len(l))
	}
}

func TestLongUserAgentDoesNotAlertOnSecondLogin(t *testing.T) {
	// The browser token sits past byte 255, so it is cut before detection and storage.
	ua := "Mozilla/5.0 (Windows NT 10.0; " + strings.Repeat("x", 300) + ") Chrome/120.0 Safari/537.36"
	svc := newService(&memStore{})
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		e, err := svc.Record(ctx, 1, int64(i+1), "203.0.113.10", ua)
		if err != nil {
			t.Fatal(err)
		}
		if e.IsNewDevice {
			t.Fatalf("login %d alerted for the same long user agent", i)
		}
		if len(e.UserAgent) > 255 {
			t.Fatalf("stored user agent has %d bytes", len(e.UserAgent))
		}
	}
}

func TestTruncateKeepsValidUTF8(t *testing.T) {
	// "é" is two bytes, so a cut at byte 255 would split it.
	s := strings.Repeat("a", 254) + "é" + "tail"
	got := truncate(s, 255)
	if !utf8.ValidString(got) || len(got) > 255 {
		t.Fatalf("truncate = %d bytes, valid=%v", len(got), utf8.ValidString(got))
	}
	if got != strings.Repeat("a", 254) {
		t.Fatalf("unexpected result %q", got)
	}
	if truncate("abc", 255) != "abc" {
		t.Fatal("short strings must be unchanged")
	}
}

func TestDeviceFamilyUnknown(t *testing.T) {
	if got := DeviceFamily("curl/8.0"); got != "aparelho desconhecido" {
		t.Fatalf("unknown device = %q", got)
	}
}
