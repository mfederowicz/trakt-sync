// Package handlers used to handle module actions
package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/mfederowicz/trakt-sync/writer"
)

// PeopleFollowHandler struct for handler
type PeopleFollowHandler struct{}

// Handle to handle people: follow action
func (h PeopleFollowHandler) Handle(options *str.Options, client *trakt.Client) error {
	if len(options.ID) == consts.ZeroValue {
		return errors.New(consts.EmptyPersonIDMsg)
	}

	result, resp, err := client.People.FollowPerson(cli.ContextFromOptions(options), options.ID)
	if err != nil {
		return h.followError(options.ID, err)
	}

	if resp.StatusCode == http.StatusCreated {
		printer.Printf("followed person %s\n", options.ID)
	} else {
		printer.Printf("you already follow person %s\n", options.ID)
	}

	jsonData, err := json.MarshalIndent(result, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}
	printer.Println("write data to:" + options.Output)
	writer.WriteJSON(options, jsonData)

	return nil
}

func (PeopleFollowHandler) followError(id string, err error) error {
	if vipErr := vipOnlyError("people -a follow", err); vipErr != nil {
		return vipErr
	}

	var notFound *trakt.NotFoundError
	if errors.As(err, &notFound) {
		return fmt.Errorf(consts.PersonNotFoundWithID, id)
	}

	var conflict *trakt.ConflictError
	if errors.As(err, &conflict) {
		return fmt.Errorf(consts.PersonNotFollowable, id)
	}

	// only VIP users get this far, so there is no upgrade page to open
	var limits *trakt.UpgradeUserLimitsError
	if errors.As(err, &limits) {
		return fmt.Errorf(consts.FollowedPeopleLimit, err)
	}

	return fmt.Errorf("follow error: %w", err)
}
