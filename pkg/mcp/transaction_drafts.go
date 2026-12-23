package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Transactions prepared by add_transaction wait here until confirm_transaction saves them
// (ADR-0011). Drafts live only in memory: a restart drops them and the client prepares again.
const (
	transactionDraftTTL        = 15 * time.Minute
	maxTransactionDraftsOfUser = 20
)

type transactionDraft struct {
	uid         int64
	fingerprint string
	transaction models.Transaction
	tagIds      []int64
	expiresAt   time.Time
}

type transactionDraftStore struct {
	mu     sync.Mutex
	drafts map[string]*transactionDraft
	now    func() time.Time // replaced by tests
}

var transactionDrafts = newTransactionDraftStore()

func newTransactionDraftStore() *transactionDraftStore {
	return &transactionDraftStore{drafts: make(map[string]*transactionDraft), now: time.Now}
}

// put stores a draft and returns its confirmation id and expiry. An identical draft of the
// same user that is still pending keeps its id and expiry.
func (s *transactionDraftStore) put(uid int64, transaction *models.Transaction, tagIds []int64) (string, time.Time, error) {
	sortedTagIds := slices.Clone(tagIds)
	slices.Sort(sortedTagIds)
	fingerprint := fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%v|%q", transaction.Type, transaction.TransactionTime, transaction.TimezoneUtcOffset,
		transaction.AccountId, transaction.Amount, transaction.RelatedAccountId, transaction.RelatedAccountAmount, transaction.CategoryId, sortedTagIds, transaction.Comment)

	random := make([]byte, 16)

	if _, err := rand.Read(random); err != nil {
		return "", time.Time{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	count := 0
	oldestId := ""

	for id, draft := range s.drafts {
		if !now.Before(draft.expiresAt) {
			delete(s.drafts, id)
			continue
		}

		if draft.uid != uid {
			continue
		}

		if draft.fingerprint == fingerprint {
			return id, draft.expiresAt, nil
		}

		count++

		if oldestId == "" || draft.expiresAt.Before(s.drafts[oldestId].expiresAt) {
			oldestId = id
		}
	}

	if count >= maxTransactionDraftsOfUser {
		delete(s.drafts, oldestId)
	}

	id := "mcp-" + hex.EncodeToString(random)
	expiresAt := now.Add(transactionDraftTTL)
	s.drafts[id] = &transactionDraft{
		uid:         uid,
		fingerprint: fingerprint,
		transaction: *transaction,
		tagIds:      slices.Clone(tagIds),
		expiresAt:   expiresAt,
	}

	return id, expiresAt, nil
}

// get returns a copy of a pending draft of the user. Saving changes the model, so callers
// never get the stored one.
func (s *transactionDraftStore) get(uid int64, id string) (*transactionDraft, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	draft, exists := s.drafts[id]

	if !exists || draft.uid != uid || !s.now().Before(draft.expiresAt) {
		return nil, false
	}

	draftCopy := *draft
	draftCopy.tagIds = slices.Clone(draft.tagIds)

	return &draftCopy, true
}

func (s *transactionDraftStore) remove(uid int64, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if draft, exists := s.drafts[id]; exists && draft.uid == uid {
		delete(s.drafts, id)
	}
}
