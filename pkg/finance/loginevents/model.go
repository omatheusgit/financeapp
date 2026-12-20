// Package loginevents records successful logins and tells the owner when a session was opened from a
// device that was not seen before (issue #178). A device is the pair "browser and system family" plus
// the client network prefix (/24 for IPv4, /64 for IPv6). The first login of a user never alerts.
package loginevents

// HistorySize is how many previous events are compared with a new login.
const HistorySize = 200

// ListSize is how many events the list endpoint returns.
const ListSize = 20

// Event is one successful login.
type Event struct {
	EventId         string `xorm:"VARCHAR(36) PK NOT NULL" json:"id"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	TokenId         int64  `xorm:"NOT NULL" json:"tokenId,string"`
	ClientIp        string `xorm:"VARCHAR(64) NOT NULL" json:"clientIp"`
	UserAgent       string `xorm:"VARCHAR(255) NOT NULL" json:"userAgent"`
	IsNewDevice     bool   `xorm:"NOT NULL" json:"isNewDevice"`
	Acknowledged    bool   `xorm:"NOT NULL" json:"acknowledged"`
	CreatedUnixTime int64  `xorm:"NOT NULL" json:"createdUnixTime"`
}

// TableName returns the database table name.
func (Event) TableName() string { return "finance_login_event" }

// View is an event as the API returns it, with a readable device name.
type View struct {
	Event
	Device string `json:"device"`
}
