// Package handlers used to handle module actions
package handlers

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/mfederowicz/trakt-sync/writer"
)

// RecommendationsPeopleHandler struct for handler
type RecommendationsPeopleHandler struct{}

// Handle to handle recommendations: people action
func (r RecommendationsPeopleHandler) Handle(options *str.Options, client *trakt.Client) error {
	if options.Hide && options.Unhide {
		return errors.New(consts.HideUnhideConflictMsg)
	}
	if options.Hide || options.Unhide {
		return r.changeHidden(options, client)
	}

	result, _, err := client.Recommendations.GetPeopleRecommendations(cli.ContextFromOptions(options))
	if vipErr := vipOnlyError("recommendations -a people", err); vipErr != nil {
		return vipErr
	}
	if err != nil {
		return fmt.Errorf("fetch people recommendations error: %w", err)
	}

	printer.Printf("Found %d result \n", len(result.People))
	jsonData, err := json.MarshalIndent(result, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}
	printer.Println("write data to:" + options.Output)
	writer.WriteJSON(options, jsonData)

	return nil
}

func (RecommendationsPeopleHandler) changeHidden(options *str.Options, client *trakt.Client) error {
	if len(options.InternalID) == consts.ZeroValue {
		return errors.New(consts.EmptyPersonIDMsg)
	}

	name, change := "hide", client.Recommendations.HidePersonRecommendation
	if options.Unhide {
		name, change = "unhide", client.Recommendations.UnhidePersonRecommendation
	}

	_, err := change(cli.ContextFromOptions(options), options.InternalID)
	if vipErr := vipOnlyError("recommendations -a people -"+name, err); vipErr != nil {
		return vipErr
	}
	var notFound *trakt.NotFoundError
	if errors.As(err, &notFound) {
		return fmt.Errorf(consts.PersonNotFoundWithID, options.InternalID)
	}
	if err != nil {
		return fmt.Errorf("%s recommendation error: %w", name, err)
	}

	printer.Printf("result: success, %s recommendation for:%s \n", name, options.InternalID)
	return nil
}
