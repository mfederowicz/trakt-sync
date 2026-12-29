// Package cmds used for commands modules
package cmds

import (
	"errors"
	"fmt"

	"github.com/mfederowicz/trakt-sync/cfg"
	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/handlers"
)

var (
	_recommendationsInternalID        = RecommendationsCmd.Flag.String("i", cfg.DefaultConfig().InternalID, consts.TraktIDUsage)
	_recommendationsAction            = RecommendationsCmd.Flag.String("a", cfg.DefaultConfig().Action, consts.ActionUsage)
	_recommendationsHide              = RecommendationsCmd.Flag.Bool("hide", cfg.DefaultConfig().Hide, consts.HideUsage)
	_recommendationsUnhide            = RecommendationsCmd.Flag.Bool("unhide", false, consts.UnhideUsage)
	_recommendationsIgnoreCollected   = RecommendationsCmd.Flag.String("ignore_collected", string(cfg.DefaultConfig().IgnoreCollected), consts.IgnoreCollectedUsage)
	_recommendationsIgnoreWatchlisted = RecommendationsCmd.Flag.String("ignore_watchlisted", string(cfg.DefaultConfig().IgnoreWatchlisted), consts.IgnoreWatchlistedUsage)
	_recommendationsIgnoreWatched     = RecommendationsCmd.Flag.String("ignore_watched", string(cfg.DefaultConfig().IgnoreWatched), consts.IgnoreWatchedUsage)
	_recommendationsWatchWindow       = RecommendationsCmd.Flag.Int("watch_window", cfg.DefaultConfig().WatchWindow, consts.WatchWindowUsage)
	_recommendationsFilters           = newMediaFilterFlags(&RecommendationsCmd.Flag)
	_recommendationsTheme             = RecommendationsCmd.Flag.String("theme", consts.EmptyString, consts.ThemeUsage)
)

// RecommendationsCmd manage movie, shows and people recommendations for user.
var RecommendationsCmd = &Command{
	Name:    "recommendations",
	Usage:   "",
	Summary: "Recommendations manage movie, shows and people recommendations for user",
	Help:    `recommendations command`,
}

func recommendationsFunc(cmd *Command, _ ...string) error {
	options := cmd.Options
	client := cmd.Client
	options = cmd.UpdateOptionsWithCommandFlags(options)
	var handler handlers.RecommendationsHandler
	var recommendationsHandlers = map[string]handlers.Handler{
		consts.Movies: handlers.RecommendationsMoviesHandler{},
		consts.Shows:  handlers.RecommendationsShowsHandler{},
		consts.People: handlers.RecommendationsPeopleHandler{},
	}
	handler, err := cmd.common.GetHandlerForMap(options.Action, recommendationsHandlers)

	if err != nil {
		cmd.common.GenActionsUsage(cmd.Name, []string{consts.Movies, consts.Shows, consts.People})
		return unknownActionError(cmd.Name, options.Action)
	}

	if options.Unhide && options.Action != consts.People {
		return fmt.Errorf("%s/%s: %w", cmd.Name, options.Action, errors.New(consts.UnhideOnlyPeopleMsg))
	}

	err = handler.Handle(options, client)
	if err != nil {
		return fmt.Errorf("%s/%s: %w", cmd.Name, options.Action, err)
	}

	return nil
}

func init() {
	RecommendationsCmd.Run = recommendationsFunc
}
