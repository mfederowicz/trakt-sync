// Package handlers used to handle module actions
package handlers

import (
	"errors"
	"fmt"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
)

// PeopleUnfollowHandler struct for handler
type PeopleUnfollowHandler struct{}

// Handle to handle people: unfollow action
func (PeopleUnfollowHandler) Handle(options *str.Options, client *trakt.Client) error {
	if len(options.ID) == consts.ZeroValue {
		return errors.New(consts.EmptyPersonIDMsg)
	}

	_, err := client.People.UnfollowPerson(cli.ContextFromOptions(options), options.ID)
	var notFound *trakt.NotFoundError
	if errors.As(err, &notFound) {
		return fmt.Errorf(consts.PersonNotFoundWithID, options.ID)
	}
	if err != nil {
		return fmt.Errorf("unfollow error: %w", err)
	}

	printer.Printf("unfollowed person %s\n", options.ID)
	return nil
}
