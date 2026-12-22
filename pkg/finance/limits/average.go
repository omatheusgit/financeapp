package limits

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// averageMonths is how many full months the suggestion looks back.
const averageMonths = 3

// CategoryAverage is the usual monthly spending of a category, to help choose a limit.
type CategoryAverage struct {
	// Amount is in centavos.
	Amount int64 `json:"amount"`
	// Months is how many of the previous months had any expense and entered the average.
	Months int `json:"months"`
}

// Average returns what the category (with its subcategories) cost per month over the three
// months before year/month. Months without any expense at all are left out, so someone who
// started using the app last month is not told a third of what they spend.
func (s *Service) Average(ctx context.Context, uid, categoryId int64, year, month int, loc *time.Location) (*CategoryAverage, error) {
	if err := ValidateMonth(year, month); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	categories, err := s.Categories.ExpenseCategories(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := &CategoryAverage{}
	var total int64

	for _, c := range categories {
		if c.CategoryId != categoryId {
			continue
		}

		for back := 1; back <= averageMonths; back++ {
			key := MonthKey(year, month) - back
			spent, _, err := s.Spending.ExpenseByCategory(ctx, uid, key/12, key%12+1, loc)
			if err != nil {
				return nil, err
			}

			if len(spent) == 0 {
				continue
			}

			result.Months++
			total += CategorySpent(c, categories, spent)
		}

		if result.Months > 0 {
			result.Amount = (total + int64(result.Months)/2) / int64(result.Months)
		}

		return result, nil
	}

	return nil, errs.ErrTransactionCategoryNotFound
}
