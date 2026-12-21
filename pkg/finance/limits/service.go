package limits

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Store keeps limits. Every method is scoped to one user.
type Store interface {
	ListActive(ctx context.Context, uid int64) ([]*Limit, error)
	// Get returns nil when the limit does not exist, is deleted or belongs to another user.
	Get(ctx context.Context, uid int64, limitId int64) (*Limit, error)
	Insert(ctx context.Context, limit *Limit) error
	// UpdateValues changes amount and valid_from of an active limit of the user.
	UpdateValues(ctx context.Context, limit *Limit) error
	// SoftDelete marks active limits of the user as deleted.
	SoftDelete(ctx context.Context, uid int64, limitIds []int64) error
}

// Categories reads the user's expense categories from the base.
type Categories interface {
	ExpenseCategories(ctx context.Context, uid int64) ([]*models.TransactionCategory, error)
}

// Spending reads the user's expenses per category in a month from the base.
type Spending interface {
	// ExpenseByCategory returns the expense amount per category id, in centavos, and whether
	// expenses in another currency than the user's default were left out.
	ExpenseByCategory(ctx context.Context, uid int64, year, month int, loc *time.Location) (map[int64]int64, bool, error)
}

// Service holds the business rules of the limits module.
type Service struct {
	Store      Store
	Categories Categories
	Spending   Spending
}

// SaveRequest is the body of add.json. Amount is in centavos.
type SaveRequest struct {
	CategoryId     int64 `json:"categoryId,string" binding:"required,min=1"`
	Amount         int64 `json:"amount" binding:"required,min=1"`
	ValidFromYear  int   `json:"validFromYear" binding:"required"`
	ValidFromMonth int   `json:"validFromMonth" binding:"required,min=1,max=12"`
}

// ModifyRequest is the body of modify.json.
type ModifyRequest struct {
	Id             int64 `json:"id,string" binding:"required,min=1"`
	Amount         int64 `json:"amount" binding:"required,min=1"`
	ValidFromYear  int   `json:"validFromYear" binding:"required"`
	ValidFromMonth int   `json:"validFromMonth" binding:"required,min=1,max=12"`
}

// DeleteRequest is the body of delete.json. AllVersions also deletes the older and newer
// limits of the same category, so the category has no limit in any month.
type DeleteRequest struct {
	Id          int64 `json:"id,string" binding:"required,min=1"`
	AllVersions bool  `json:"allVersions"`
}

func (s *Service) checkCategory(ctx context.Context, uid, categoryId int64) error {
	categories, err := s.Categories.ExpenseCategories(ctx, uid)
	if err != nil {
		return err
	}

	for _, c := range categories {
		if c.CategoryId == categoryId {
			return nil
		}
	}

	return errs.ErrTransactionCategoryNotFound
}

func findSameMonth(limits []*Limit, categoryId int64, year, month int, exceptId int64) *Limit {
	for _, l := range limits {
		if l.CategoryId == categoryId && l.ValidFromYear == year && l.ValidFromMonth == month && l.LimitId != exceptId {
			return l
		}
	}

	return nil
}

// List returns every active limit of the user, history included.
func (s *Service) List(ctx context.Context, uid int64) ([]*Limit, error) {
	return s.Store.ListActive(ctx, uid)
}

// Save sets the limit of a category from a month on. If the category already has a limit
// starting in that same month, its amount is replaced; otherwise a new row is added and
// older rows stay for the months before it.
func (s *Service) Save(ctx context.Context, uid int64, req *SaveRequest) (*Limit, error) {
	if err := ValidateValues(req.Amount, req.ValidFromYear, req.ValidFromMonth); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := s.checkCategory(ctx, uid, req.CategoryId); err != nil {
		return nil, err
	}

	limits, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	if existing := findSameMonth(limits, req.CategoryId, req.ValidFromYear, req.ValidFromMonth, 0); existing != nil {
		existing.Amount = req.Amount
		if err := s.Store.UpdateValues(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	limit := &Limit{
		Uid:            uid,
		CategoryId:     req.CategoryId,
		Amount:         req.Amount,
		ValidFromYear:  req.ValidFromYear,
		ValidFromMonth: req.ValidFromMonth,
	}

	if err := s.Store.Insert(ctx, limit); err != nil {
		// The unique key on active limits (uid, category, starting month) rejected the row:
		// a concurrent or retried request added it first. Apply this amount to that row.
		if limits, listErr := s.Store.ListActive(ctx, uid); listErr == nil {
			if existing := findSameMonth(limits, req.CategoryId, req.ValidFromYear, req.ValidFromMonth, 0); existing != nil {
				existing.Amount = req.Amount
				if err := s.Store.UpdateValues(ctx, existing); err != nil {
					return nil, err
				}
				return existing, nil
			}
		}
		return nil, err
	}

	return limit, nil
}

// Modify corrects the amount or the first month of one limit row.
func (s *Service) Modify(ctx context.Context, uid int64, req *ModifyRequest) (*Limit, error) {
	if err := ValidateValues(req.Amount, req.ValidFromYear, req.ValidFromMonth); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	limit, err := s.Store.Get(ctx, uid, req.Id)
	if err != nil {
		return nil, err
	}
	if limit == nil {
		return nil, ErrLimitNotFound
	}

	limits, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	if findSameMonth(limits, limit.CategoryId, req.ValidFromYear, req.ValidFromMonth, limit.LimitId) != nil {
		return nil, ErrLimitAlreadyExistsForMonth
	}

	limit.Amount = req.Amount
	limit.ValidFromYear = req.ValidFromYear
	limit.ValidFromMonth = req.ValidFromMonth

	if err := s.Store.UpdateValues(ctx, limit); err != nil {
		// Another request moved a row onto the same month in the meantime; the unique key kept one.
		if limits, listErr := s.Store.ListActive(ctx, uid); listErr == nil &&
			findSameMonth(limits, limit.CategoryId, req.ValidFromYear, req.ValidFromMonth, limit.LimitId) != nil {
			return nil, ErrLimitAlreadyExistsForMonth
		}
		return nil, err
	}

	return limit, nil
}

// Delete soft-deletes one limit row, or every row of its category with AllVersions.
// Deleting only one row makes the previous row (if any) apply again from that month on.
func (s *Service) Delete(ctx context.Context, uid int64, req *DeleteRequest) error {
	limit, err := s.Store.Get(ctx, uid, req.Id)
	if err != nil {
		return err
	}
	if limit == nil {
		return ErrLimitNotFound
	}

	ids := []int64{limit.LimitId}

	if req.AllVersions {
		limits, err := s.Store.ListActive(ctx, uid)
		if err != nil {
			return err
		}

		for _, l := range limits {
			if l.CategoryId == limit.CategoryId && l.LimitId != limit.LimitId {
				ids = append(ids, l.LimitId)
			}
		}
	}

	return s.Store.SoftDelete(ctx, uid, ids)
}

// Status returns every limit in force in year/month with what was spent in that month.
func (s *Service) Status(ctx context.Context, uid int64, year, month int, loc *time.Location) (*MonthStatus, error) {
	if err := ValidateMonth(year, month); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	limits, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := &MonthStatus{Year: year, Month: month, Items: []LimitStatus{}}

	if len(ApplicableLimits(limits, year, month)) == 0 {
		return result, nil
	}

	categories, err := s.Categories.ExpenseCategories(ctx, uid)
	if err != nil {
		return nil, err
	}

	spent, excluded, err := s.Spending.ExpenseByCategory(ctx, uid, year, month, loc)
	if err != nil {
		return nil, err
	}

	result.Items = BuildStatus(limits, categories, spent, year, month)
	result.OtherCurrencyExcluded = excluded

	for _, v := range spent {
		result.TotalSpent += v
	}
	AddReferences(result.Items, categories, result.TotalSpent)
	result.ReferenceSource = ReferenceSource
	result.ReferenceDate = ReferenceDate

	return result, nil
}
