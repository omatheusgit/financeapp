package installments

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
)

type fakeGoalChecker struct {
	err   error
	calls int
	uid   int64
	goal  int64
}

func (f *fakeGoalChecker) CheckGoal(_ context.Context, uid int64, goalId int64) error {
	f.calls++
	f.uid, f.goal = uid, goalId
	return f.err
}

func newTestWebContext() *core.WebContext {
	gin.SetMode(gin.TestMode)
	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginCtx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/test.json", nil)
	return core.WrapWebContext(ginCtx, nil)
}

func TestValidateGoal(t *testing.T) {
	cases := []struct {
		name      string
		goalId    int64
		checkErr  error
		wantCalls int
		wantErr   *errs.Error
	}{
		{"no goal skips the check", 0, errors.New("must not be called"), 0, nil},
		{"negative goal skips the check", -1, errors.New("must not be called"), 0, nil},
		{"active goal", 5, nil, 1, nil},
		{"archived goal", 5, goals.ErrGoalArchived, 1, goals.ErrGoalArchived},
		{"missing or other user's goal", 5, goals.ErrGoalNotFound, 1, goals.ErrGoalNotFound},
		{"storage error becomes operation failed", 5, errors.New("database is down"), 1, errs.ErrOperationFailed},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checker := &fakeGoalChecker{err: tc.checkErr}
			plan := fridgePlan()
			plan.GoalId = tc.goalId

			got := validateGoal(newTestWebContext(), checker, plan)

			if got != tc.wantErr {
				t.Fatalf("error = %v, want %v", got, tc.wantErr)
			}
			if checker.calls != tc.wantCalls {
				t.Fatalf("checker calls = %d, want %d", checker.calls, tc.wantCalls)
			}
			if tc.wantCalls > 0 && (checker.uid != plan.Uid || checker.goal != tc.goalId) {
				t.Fatalf("checked uid %d goal %d, want uid %d goal %d", checker.uid, checker.goal, plan.Uid, tc.goalId)
			}
		})
	}
}

func TestValidateRejectsNegativeGoalId(t *testing.T) {
	cases := []struct {
		name    string
		goalId  int64
		wantErr bool
	}{
		{"none", 0, false},
		{"positive", 12, false},
		{"negative", -1, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := fridgePlan()
			p.GoalId = tc.goalId
			if err := p.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}
