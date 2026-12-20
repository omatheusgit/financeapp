package loginevents

import (
	"fmt"
	"html"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/mail"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// AcknowledgeRequest is the body of acknowledge.json. An empty id acknowledges every event.
type AcknowledgeRequest struct {
	EventId string `json:"id" binding:"omitempty,max=36"`
}

// ListHandler returns the latest login events of the current user.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	events, err := Default.List(c, c.GetCurrentUid())
	if err != nil {
		log.Errorf(c, "[loginevents.ListHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return events, nil
}

// AcknowledgeHandler marks login events of the current user as seen.
func AcknowledgeHandler(c *core.WebContext) (any, *errs.Error) {
	var req AcknowledgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := Default.Acknowledge(c, c.GetCurrentUid(), req.EventId); err != nil {
		log.Errorf(c, "[loginevents.AcknowledgeHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return true, nil
}

// OnLogin records the login that just received its session token and, for a new device, sends the
// notice e-mail when SMTP is enabled. It never fails the login: errors are only logged.
func OnLogin(c *core.WebContext, user *models.User, tokenRecord core.TokenRecord) {
	if user == nil || tokenRecord == nil {
		return
	}

	event, err := Default.Record(c, user.Uid, tokenRecord.GetUserTokenId(), c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		log.Warnf(c, "[loginevents.OnLogin] cannot record login of user \"uid:%d\", because %s", user.Uid, err.Error())
		return
	}

	if event.IsNewDevice && settings.Container.GetCurrentConfig().EnableSMTP && user.Email != "" {
		go sendNotice(core.NewNullContext(), user, event)
	}
}

func sendNotice(c core.Context, user *models.User, event *Event) {
	device := html.EscapeString(DeviceFamily(event.UserAgent))
	when := time.Unix(event.CreatedUnixTime, 0).UTC().Format("02/01/2006 15:04 UTC")
	message := &mail.MailMessage{
		To:      user.Email,
		Subject: "Novo acesso à sua conta",
		Body: fmt.Sprintf("<p>Novo acesso em %s, %s.</p><p>Não foi você? Entre no app e encerre as outras sessões.</p>",
			device, when),
	}

	if err := mail.Container.SendMail(message); err != nil {
		log.Warnf(c, "[loginevents.sendNotice] cannot send notice to user \"uid:%d\", because %s", user.Uid, err.Error())
	}
}
