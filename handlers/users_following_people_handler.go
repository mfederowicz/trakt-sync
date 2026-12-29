// Package handlers used to handle module actions
package handlers

import (
	"encoding/json"
	"fmt"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/mfederowicz/trakt-sync/writer"
)

// UsersFollowingPeopleHandler struct for handler
type UsersFollowingPeopleHandler struct{}

// Handle to handle users: following_people action
func (UsersFollowingPeopleHandler) Handle(options *str.Options, client *trakt.Client) error {
	printer.Println("Get people you follow.")
	list, _, err := client.Users.GetFollowedPeople(cli.ContextFromOptions(options))
	if vipErr := vipOnlyError("users -a following_people", err); vipErr != nil {
		return vipErr
	}
	if err != nil {
		return fmt.Errorf("fetch followed people error: %w", err)
	}

	printer.Printf("Found %d result \n", len(list))
	jsonData, err := json.MarshalIndent(list, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}
	printer.Println("write data to:" + options.Output)
	writer.WriteJSON(options, jsonData)

	return nil
}
