package schedules

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// TemplateLookup returns a scheduled template of a user. It returns nil or an error when the
// template does not exist for that user.
type TemplateLookup interface {
	GetTemplate(ctx context.Context, uid, templateId int64) (*models.TransactionTemplate, error)
}

// AddOverride validates and saves an override for one of the user's own monthly templates.
func AddOverride(ctx context.Context, store Store, lookup TemplateLookup, o *Override) error {
	if err := o.Validate(); err != nil {
		return err
	}

	template, err := lookup.GetTemplate(ctx, o.Uid, o.TemplateId)
	if err != nil || template == nil || template.Uid != o.Uid || template.Deleted {
		return ErrTemplateNotFound
	}

	if !supportsOverride(template) {
		return ErrNotMonthly
	}

	return store.SaveOverride(ctx, o)
}
