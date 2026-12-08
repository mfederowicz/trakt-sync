// Package handlers used to handle module actions
package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/mfederowicz/trakt-sync/writer"
)

// UsersSavedFiltersHandler struct for handler
type UsersSavedFiltersHandler struct{}

// Handle to handle users: saved filters action
func (UsersSavedFiltersHandler) Handle(options *str.Options, client *trakt.Client) error {
	printer.Println("users saved filters handler:" + options.UserName)

	filters, resp, err := fetchUsersSavedFilters(client, options)
	if resp != nil && resp.StatusCode == http.StatusGone {
		return fmt.Errorf(consts.SavedFiltersRetiredMsg, options.Action, err)
	}
	if err != nil {
		return fmt.Errorf("fetch saved filters error:%w", err)
	}

	if vipErr := cli.HandleVIPResponse(resp, err); vipErr != nil {
		return vipErr
	}

	printer.Print("Found " + options.Action + " data \n")
	jsonData, err := json.MarshalIndent(filters, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}
	printer.Println("write data to:" + options.Output)

	writer.WriteJSON(options, jsonData)
	return nil
}

func fetchUsersSavedFilters(client *trakt.Client, options *str.Options) ([]*str.SavedFilter, *str.Response, error) {
	lists, resp, err := client.Users.GetSavedFilters(
		cli.ContextFromOptions(options),
		options.Type,
	)

	return lists, resp, err
}
