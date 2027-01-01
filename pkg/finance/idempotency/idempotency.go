// Package idempotency stores durable idempotency keys (issue #175). A client sends one key per
// entry; the server remembers which resource the key created and returns that resource on every
// replay, for days, across restarts. The key is written in the same database transaction as the
// resource, so a crash never leaves a resource without its key or a key without its resource.
package idempotency

import (
	"errors"
	"regexp"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// Scopes of the endpoints that accept a key. A key is unique per user and scope.
const (
	ScopeTransaction        = "transaction"
	ScopeInstallmentPlan    = "installment_plan"
	ScopeGoalWithJar        = "goal_with_jar"
	ScopeGoalContribution   = "goal_contribution"
	ScopeSavingsBox         = "savings_box"
	ScopeLoan               = "loan"
	ScopeLoanPayment        = "loan_payment"
	ScopeLoanInterest       = "loan_interest"
	ScopeLoanWriteOff       = "loan_write_off"
	ScopeInvestment         = "investment"
	ScopeInvestmentMovement = "investment_movement"
	ScopeInvestmentDividend = "investment_dividend"
	// ScopeInvestmentDividendReceipt marks an expected dividend as received.
	ScopeInvestmentDividendReceipt = "investment_dividend_receipt"
)

// Header is the request header that carries the key.
const Header = "Idempotency-Key"

// Key length limits and retention.
const (
	MinKeyLength = 8
	MaxKeyLength = 64
	Retention    = 30 * 24 * time.Hour
)

// ErrInvalidKey is returned for a key that is not 8-64 characters of [A-Za-z0-9_-].
var ErrInvalidKey = errors.New("idempotency key must have 8 to 64 characters of letters, digits, '_' or '-'")

// errConflict rolls back a transaction whose key was stored by a concurrent request first.
var errConflict = errors.New("idempotency key already stored")

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

// ValidateKey checks the key format.
func ValidateKey(key string) error {
	if !keyPattern.MatchString(key) {
		return ErrInvalidKey
	}

	return nil
}

// ApiError maps ErrInvalidKey to a 400 response.
func ApiError(err error) *errs.Error {
	if errors.Is(err, ErrInvalidKey) {
		return errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return errs.Or(err, errs.ErrOperationFailed)
}

func db(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

// Lookup returns the resource id stored for the key, if any.
func Lookup(c core.Context, uid int64, scope, key string) (string, bool, error) {
	var resourceId string

	found, err := db(uid).NewSession(c).Table("finance_idempotency_key").Cols("resource_id").
		Where("uid=? AND scope=? AND idem_key=?", uid, scope, key).Get(&resourceId)
	if err != nil {
		return "", false, err
	}

	return resourceId, found, nil
}

// remember stores the key inside sess. It returns false when the key already exists.
// INSERT ... ON CONFLICT DO NOTHING keeps a PostgreSQL transaction usable after a conflict.
func remember(sess datastore.DatabaseSession, uid int64, scope, key, resourceId string, now time.Time) (bool, error) {
	result, err := sess.Exec("INSERT INTO finance_idempotency_key (uid, scope, idem_key, resource_id, created_unix_time) VALUES (?, ?, ?, ?, ?) ON CONFLICT (uid, scope, idem_key) DO NOTHING",
		uid, scope, key, resourceId, now.Unix())
	if err != nil {
		return false, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return n == 1, nil
}

// Remember stores the key inside the caller's database transaction. When a concurrent replay
// stored the key first it returns ErrAlreadyStored; the caller returns the error so its
// transaction rolls back, then calls Resolve to answer with the stored resource.
func Remember(sess datastore.DatabaseSession, uid int64, scope, key, resourceId string) error {
	stored, err := remember(sess, uid, scope, key, resourceId, time.Now())
	if err != nil {
		return err
	}
	if !stored {
		return ErrAlreadyStored
	}

	return nil
}

// ErrAlreadyStored is returned by Remember when the key belongs to another request.
var ErrAlreadyStored = errConflict

// ReplayAfterError resolves a request that failed validation because a concurrent request with the
// same key committed first (for example its pictures are already attached, or the opening balance
// already exists). It only acts when the key is not empty and err is one of replayable; then the
// stored resource id is returned with found=true. In every other case, including a key that is not
// stored, found is false and the caller keeps the original error.
func ReplayAfterError(c core.Context, uid int64, scope, key string, err error, replayable ...error) (resourceId string, found bool, lookupErr error) {
	if key == "" || err == nil {
		return "", false, nil
	}

	for _, target := range replayable {
		if errors.Is(err, target) {
			return Lookup(c, uid, scope, key)
		}
	}

	return "", false, nil
}

// Run creates a resource at most once per (uid, scope, key). create runs inside a database
// transaction and must return the new resource id; the key is stored in the same transaction.
// A replay, including a concurrent one that lost the race, returns the stored resource id with
// replayed=true and creates nothing. An empty key disables idempotency and just runs create.
func Run(c core.Context, uid int64, scope, key string, create func(sess datastore.DatabaseSession) (string, error)) (resourceId string, replayed bool, err error) {
	if key == "" {
		err = db(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
			resourceId, err = create(sess)
			return err
		})
		return resourceId, false, err
	}

	if err = ValidateKey(key); err != nil {
		return "", false, err
	}

	if stored, found, lookupErr := Lookup(c, uid, scope, key); lookupErr != nil {
		return "", false, lookupErr
	} else if found {
		return stored, true, nil
	}

	err = db(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		id, createErr := create(sess)
		if createErr != nil {
			return createErr
		}

		resourceId = id
		return Remember(sess, uid, scope, key, id)
	})
	if errors.Is(err, ErrAlreadyStored) {
		stored, found, lookupErr := Lookup(c, uid, scope, key)
		if lookupErr != nil {
			return "", false, lookupErr
		}
		if !found {
			return "", false, err
		}

		return stored, true, nil
	}

	return resourceId, false, err
}

// PurgeAll purges every user data database shard.
func PurgeAll(c core.Context, now time.Time) error {
	for i := 0; i < datastore.Container.UserDataStore.Count(); i++ {
		err := datastore.Container.UserDataStore.Get(i).DoTransaction(c, func(sess datastore.DatabaseSession) error {
			_, err := sess.Exec("DELETE FROM finance_idempotency_key WHERE created_unix_time < ?", now.Add(-Retention).Unix())
			return err
		})
		if err != nil {
			return err
		}
	}

	return nil
}
