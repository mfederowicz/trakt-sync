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
	"github.com/mfederowicz/trakt-sync/uri"
	"github.com/mfederowicz/trakt-sync/writer"
)

// UsersFollowingPeopleTitlesHandler struct for handler
type UsersFollowingPeopleTitlesHandler struct{}

// Handle to handle users: following_people_titles action
func (UsersFollowingPeopleTitlesHandler) Handle(options *str.Options, client *trakt.Client) error {
	printer.Println("Get upcoming titles from people you follow.")
	list, err := fetchAllPages(client, options, consts.DefaultPage, func(opts *uri.ListOptions) ([]*str.FollowedPersonTitle, *str.Response, error) {
		return client.Users.GetFollowedPeopleTitles(cli.ContextFromOptions(options), opts)
	})
	if vipErr := vipOnlyError("users -a following_people_titles", err); vipErr != nil {
		return vipErr
	}
	if err != nil {
		return fmt.Errorf("fetch followed people titles error: %w", err)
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
