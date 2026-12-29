// Package trakt is a Go client for the Trakt API
package trakt

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/test"
)

func TestPeopleServiceFollowPerson(t *testing.T) {
	for _, status := range []int{http.StatusCreated, http.StatusOK} {
		status := status
		t.Run(http.StatusText(status), func(t *testing.T) {
			setup := Setup()
			defer setup.Teardown()
			setup.Mux.HandleFunc("/people/bryan-cranston/follow", func(w http.ResponseWriter, r *http.Request) {
				test.AssertMethod(t, r, http.MethodPost)
				w.WriteHeader(status)
				test.SafeFprint(w, `{"followed_at":"2026-12-28T20:06:06Z","person":{"name":"Bryan Cranston"}}`)
			})

			got, resp, err := setup.Client.People.FollowPerson(context.Background(), "bryan-cranston")
			test.AssertNilError(t, err)
			test.AssertNoDiff(t, status, resp.StatusCode)
			if got.FollowedAt == nil {
				t.Error("followed_at is missing")
			}
			test.AssertNoDiff(t, &str.Person{Name: str.String("Bryan Cranston")}, got.Person)
		})
	}
}

func TestPeopleServiceFollowPersonForbidden(t *testing.T) {
	setup := Setup()
	defer setup.Teardown()
	setup.Mux.HandleFunc("/people/bryan-cranston/follow", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		test.SafeFprint(w, `{"error":"vip_required"}`)
	})

	got, _, err := setup.Client.People.FollowPerson(context.Background(), "bryan-cranston")
	var forbidden *ForbiddenError
	if got != nil || !errors.As(err, &forbidden) {
		t.Fatalf("got %v, %v, want nil and a *ForbiddenError", got, err)
	}
}

func TestPeopleServiceUnfollowPerson(t *testing.T) {
	setup := Setup()
	defer setup.Teardown()
	setup.Mux.HandleFunc("/people/bryan-cranston/follow", func(w http.ResponseWriter, r *http.Request) {
		test.AssertMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	resp, err := setup.Client.People.UnfollowPerson(context.Background(), "bryan-cranston")
	test.AssertNilError(t, err)
	test.AssertNoDiff(t, http.StatusNoContent, resp.StatusCode)
}
