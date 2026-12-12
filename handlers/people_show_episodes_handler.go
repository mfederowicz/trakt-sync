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
	"github.com/mfederowicz/trakt-sync/uri"
	"github.com/mfederowicz/trakt-sync/writer"
)

// PeopleShowEpisodesHandler struct for handler
type PeopleShowEpisodesHandler struct{}

// Handle to handle people: show_episodes action
func (p PeopleShowEpisodesHandler) Handle(options *str.Options, client *trakt.Client) error {
	if len(options.ID) == consts.ZeroValue {
		return errors.New(consts.EmptyPersonIDMsg)
	}
	if len(options.ShowID) == consts.ZeroValue {
		return errors.New(consts.EmptyPeopleShowIDMsg)
	}
	printer.Println("Get show episode credits")
	result, err := p.fetchShowEpisodeCredits(client, options, consts.DefaultPage)
	if err != nil {
		return fmt.Errorf("fetch show episode credits error:%w", err)
	}

	printer.Printf("Found %d result \n", len(result))
	jsonData, err := json.MarshalIndent(result, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}
	printer.Println("write data to:" + options.Output)

	writer.WriteJSON(options, jsonData)

	return nil
}

func (p PeopleShowEpisodesHandler) fetchShowEpisodeCredits(client *trakt.Client, options *str.Options, page int) ([]*str.PersonShowEpisodeCredit, error) {
	opts := uri.ListOptions{Page: page, Limit: options.PerPage, Extended: options.ExtendedInfo}
	list, resp, err := client.People.GetShowEpisodeCredits(
		cli.ContextFromOptions(options),
		options.ID,
		options.ShowID,
		&opts,
	)
	if err != nil {
		return nil, err
	}

	if client.HavePages(page, resp, options.PagesLimit) {
		waitPageDelay()
		nextPageItems, err := p.fetchShowEpisodeCredits(client, options, page+consts.NextPageStep)
		if err != nil {
			return nil, err
		}
		list = append(list, nextPageItems...)
	}
	return list, nil
}
