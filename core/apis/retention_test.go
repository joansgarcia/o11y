package apis_test

import (
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
)

const (
	day            = 24 * time.Hour
	expiredMessage = "expired Events deleted"
)

func TestEventsOlderThanTheRetentionPeriodAreDeletedAndTheIssueKeepsItsTotals(t *testing.T) {
	clock := NewClock()
	a := startAppWithAdmin(t, "ana@example.com", WithClock(clock))
	project := addProject(t, a, "shop")
	recordEvent(t, a, project, "cart", clock.Now().Add(-31*day), "u1")
	issue := recordEvent(t, a, project, "cart", clock.Now().Add(-29*day), "u2")

	a, cookie := restartWithRetention(t, a, clock, 30)

	if latest := queryEvent(t, a, cookie, issue, "latest"); latest.PreviousID != "" {
		t.Errorf("previous Event = %s, want the one of 31 days ago deleted", latest.PreviousID)
	}
	var got struct {
		Issue struct {
			EventCount int `json:"event_count"`
			UserCount  int `json:"user_count"`
		} `json:"issue"`
	}
	getJSON(t, a, cookie, "/api/issues/"+issue, &got)
	if got.Issue.EventCount != 2 || got.Issue.UserCount != 2 {
		t.Errorf("issue = %+v, want its totals of 2 Events and 2 Users", got.Issue)
	}
}

func TestIssueLeftWithoutEventsIsDeletedAndCreatedAnewWhenItReturns(t *testing.T) {
	for _, status := range []engine.Status{engine.StatusOpen, engine.StatusResolved, engine.StatusIgnored} {
		t.Run(string(status), func(t *testing.T) {
			clock := NewClock()
			a := startAppWithAdmin(t, "ana@example.com", WithClock(clock))
			project := addProject(t, a, "shop")
			expired := recordEvent(t, a, project, "cart", clock.Now().Add(-31*day), "u1")
			setStatus(t, a, expired, status)

			a, cookie := restartWithRetention(t, a, clock, 30)

			if list := queryIssues(t, a, cookie, ""); len(list.Issues) != 0 {
				t.Errorf("issues = %v, want none", titles(list))
			}
			returned := recordEvent(t, a, project, "cart", clock.Now(), "u1")
			var got struct {
				Issue struct {
					Status      string  `json:"status"`
					EventCount  int     `json:"event_count"`
					UserCount   int     `json:"user_count"`
					RegressedAt *string `json:"regressed_at"`
				} `json:"issue"`
			}
			getJSON(t, a, cookie, "/api/issues/"+returned, &got)
			if i := got.Issue; returned == expired || i.Status != "open" || i.EventCount != 1 || i.UserCount != 1 || i.RegressedAt != nil {
				t.Errorf("issue = %+v, want a new open one with 1 Event, 1 User and no Regression", i)
			}
		})
	}
}

func restartWithRetention(t *testing.T, a *App, clock *Clock, days int) (*App, map[string]string) {
	t.Helper()

	a.Stop(t)
	logs := &Logs{}
	restarted := startAppAt(t, a.DataDir, WithClock(clock), WithLogs(logs), WithRetentionDays(days))
	logs.Wait(t, expiredMessage)
	return restarted, signIn(t, restarted, "ana@example.com")
}
