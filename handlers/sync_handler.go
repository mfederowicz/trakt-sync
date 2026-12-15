// Package handlers used to handle module actions
package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mfederowicz/trakt-sync/cli"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/trakt"
	"github.com/mfederowicz/trakt-sync/writer"
)

// SyncHandler interface to handle sync module action
type SyncHandler interface {
	Handle(options *str.Options, client *trakt.Client) error
}

// syncProgressFetch fetches one page of up next or watched progress
type syncProgressFetch func(ctx context.Context, page int) ([]*str.ShowProgress, *str.Response, error)

// fetchSyncProgress fetches every page of up next or watched progress
func fetchSyncProgress(client *trakt.Client, options *str.Options, page int, fetch syncProgressFetch) ([]*str.ShowProgress, error) {
	list, resp, err := fetch(cli.ContextFromOptions(options), page)
	if err != nil {
		return nil, err
	}

	// Check if there are more pages
	if MorePages(client, page, resp, options) {
		waitPageDelay()
		// Fetch items from the next page
		nextPageItems, err := fetchSyncProgress(client, options, page+consts.NextPageStep, fetch)
		if err != nil {
			return nil, err
		}
		// Append items from the next page to the current page
		list = append(list, nextPageItems...)
	}

	return list, nil
}

// fetchSyncProgressUntilEmpty fetches every page of up next progress. Trakt sends placeholder X-Pagination-*-Count
// values on these routes, so paging goes on until a page comes back empty (or -pages_limit is reached), not by the counts.
func fetchSyncProgressUntilEmpty(options *str.Options, page int, fetch syncProgressFetch) ([]*str.ShowProgress, error) {
	list, resp, err := fetch(cli.ContextFromOptions(options), page)
	if err != nil {
		return nil, err
	}

	_, paginated := resp.Header[trakt.HeaderPaginationPage]
	if !paginated || len(list) == consts.ZeroValue {
		return list, nil
	}
	if options.PagesLimit > consts.ZeroValue && page >= options.PagesLimit {
		printer.Printf(consts.PagesLimitMoreMsg, options.PagesLimit)
		return list, nil
	}

	waitPageDelay()
	nextPageItems, err := fetchSyncProgressUntilEmpty(options, page+consts.NextPageStep, fetch)
	if err != nil {
		return nil, err
	}

	return append(list, nextPageItems...), nil
}

// writeSyncProgress writes up next or watched progress to the output file
func writeSyncProgress(options *str.Options, result []*str.ShowProgress) error {
	printer.Printf("Found %d shows\n", len(result))
	jsonData, err := json.MarshalIndent(result, consts.EmptyString, consts.JSONDataFormat)
	if err != nil {
		return fmt.Errorf("encode %s result: %w", options.Action, err)
	}

	printer.Println("write data to:" + options.Output)
	writer.WriteJSON(options, jsonData)
	return nil
}
