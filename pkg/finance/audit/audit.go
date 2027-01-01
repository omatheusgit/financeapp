// Package audit keeps an append-only trail of financial changes: who, what, when and which request.
//
// The package only inserts rows (Record) and reads them (List). It has no function that updates or
// deletes an event, and none must be added. TestNoUpdateOrDeleteStatements enforces this.
package audit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// Actions.
const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
)

// Entity types.
const (
	EntityTransaction        = "transaction"
	EntityTransactionImport  = "transaction_import"
	EntityTransactionBatch   = "transaction_batch"
	EntityScheduleOverride   = "schedule_override"
	EntitySavingTarget       = "saving_target"
	EntityReserveSettings    = "reserve_settings"
	EntityAccount            = "account"
	EntityGoal               = "goal"
	EntityTrip               = "trip"
	EntityGoalContribution   = "goal_contribution"
	EntitySavingsCheck       = "savings_check"
	EntitySavingsBox         = "savings_box"
	EntityInstallmentPlan    = "installment_plan"
	EntityBill               = "recurring_bill"
	EntityBillOccurrence     = "bill_occurrence"
	EntityCategoryLimit      = "category_limit"
	EntityCardSettings       = "card_settings"
	EntityCardStatement      = "card_statement"
	EntityAchievement        = "achievement"
	EntityLoan               = "loan"
	EntityLoanEvent          = "loan_event"
	EntityInvestment         = "investment"
	EntityInvestmentMovement = "investment_movement"
	EntityInvestmentDividend = "investment_dividend"
)

// maxChangesBytes caps one event so a huge request cannot bloat the table. Over the cap the
// changes are replaced by {"truncated":true}.
const maxChangesBytes = 4096

// Event is one row of finance_audit_event.
type Event struct {
	EventId         int64  `xorm:"PK" json:"id,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	RequestId       string `xorm:"VARCHAR(64) NOT NULL" json:"requestId"`
	ClientIp        string `xorm:"VARCHAR(64) NOT NULL" json:"clientIp"`
	EntityType      string `xorm:"VARCHAR(32) NOT NULL" json:"entityType"`
	EntityId        string `xorm:"VARCHAR(64) NOT NULL" json:"entityId"`
	Action          string `xorm:"VARCHAR(16) NOT NULL" json:"action"`
	Changes         string `xorm:"TEXT" json:"-"`
	CreatedUnixTime int64  `xorm:"NOT NULL" json:"createdUnixTime"`
}

// TableName returns the database table name.
func (Event) TableName() string { return "finance_audit_event" }

// Record appends one event. It never fails the caller: a write error is logged and dropped, because
// the financial change it describes already happened and must not be reported as failed. It is a
// no-op for uid <= 0. changes is encoded as JSON; use Snapshot and Diff to build it.
func Record(c core.Context, uid int64, entityType, entityId, action string, changes any) {
	if uid <= 0 || entityType == "" || entityId == "" {
		return
	}

	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		log.Errorf(c, "[audit.Record] cannot generate an event id for %s %s", entityType, entityId)
		return
	}

	event := &Event{
		EventId:         id,
		Uid:             uid,
		RequestId:       truncate(c.GetContextId(), 64),
		ClientIp:        truncate(c.ClientIP(), 64),
		EntityType:      entityType,
		EntityId:        truncate(entityId, 64),
		Action:          action,
		Changes:         encode(changes),
		CreatedUnixTime: time.Now().Unix(),
	}

	if _, err := datastore.Container.UserDataStore.Choose(uid).NewSession(c).Insert(event); err != nil {
		log.Errorf(c, "[audit.Record] cannot write %s %s %s for uid %d: %s", action, entityType, entityId, uid, err.Error())
	}
}

// RecordId is Record with a numeric entity id.
func RecordId(c core.Context, uid int64, entityType string, entityId int64, action string, changes any) {
	Record(c, uid, entityType, fmt.Sprintf("%d", entityId), action, changes)
}

// IdString formats a numeric entity id.
func IdString(id int64) string { return fmt.Sprintf("%d", id) }

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}

	return s
}

func encode(changes any) string {
	if changes == nil {
		return ""
	}

	data, err := json.Marshal(changes)
	if err != nil {
		return `{"error":"unencodable"}`
	}

	if len(data) > maxChangesBytes {
		return `{"truncated":true}`
	}

	return string(data)
}

// Snapshot returns the JSON fields of a struct (as the API shows them) as a map, without the
// omitted names. Fields tagged json:"-" are never included, so the structs of the finance modules
// can be passed directly. Nil returns nil.
func Snapshot(v any, omit ...string) map[string]any {
	if v == nil || (reflect.ValueOf(v).Kind() == reflect.Pointer && reflect.ValueOf(v).IsNil()) {
		return nil
	}

	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}

	out := map[string]any{}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil
	}

	for _, name := range omit {
		delete(out, name)
	}

	return out
}

// Diff returns {"field": [old, new]} for every field whose value differs between old and next. A
// field missing on one side is reported as null there. It returns nil when nothing changed.
func Diff(old, next map[string]any) map[string][2]any {
	var out map[string][2]any

	seen := make(map[string]bool, len(next)+len(old))
	keys := make([]string, 0, len(next)+len(old))
	for _, m := range []map[string]any{old, next} {
		for k := range m {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)

	for _, k := range keys {
		if reflect.DeepEqual(old[k], next[k]) {
			continue
		}

		if out == nil {
			out = map[string][2]any{}
		}
		out[k] = [2]any{old[k], next[k]}
	}

	return out
}

// RecordUpdate records an update from two snapshots. Nothing is written when no field changed.
func RecordUpdate(c core.Context, uid int64, entityType, entityId string, old, next map[string]any) {
	changes := Diff(old, next)
	if len(changes) == 0 {
		return
	}

	Record(c, uid, entityType, entityId, ActionUpdate, changes)
}
