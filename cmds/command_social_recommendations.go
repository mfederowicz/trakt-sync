// Package cmds used for commands modules
package cmds

import (
	"github.com/mfederowicz/trakt-sync/cfg"
	"github.com/mfederowicz/trakt-sync/consts"
)

var (
	_socialRecommendationsAction            = SocialRecommendationsCmd.Flag.String("a", cfg.DefaultConfig().Action, consts.ActionUsage)
	_socialRecommendationsIgnoreCollected   = SocialRecommendationsCmd.Flag.String("ignore_collected", string(cfg.DefaultConfig().IgnoreCollected), consts.IgnoreCollectedUsage)
	_socialRecommendationsIgnoreWatched     = SocialRecommendationsCmd.Flag.String("ignore_watched", string(cfg.DefaultConfig().IgnoreWatched), consts.IgnoreWatchedUsage)
	_socialRecommendationsIgnoreWatchlisted = SocialRecommendationsCmd.Flag.String("ignore_watchlisted", string(cfg.DefaultConfig().IgnoreWatchlisted), consts.IgnoreWatchlistedUsage)
	_socialRecommendationsWatchWindow       = SocialRecommendationsCmd.Flag.Int("watch_window", cfg.DefaultConfig().WatchWindow, consts.WatchWindowUsage)
)

// SocialRecommendationsCmd returns movie and show recommendations based on the people the user follows.
var SocialRecommendationsCmd = &Command{
	Name:    "social_recommendations",
	Usage:   "",
	Summary: "Movie and show recommendations based on the people you follow.",
	Help:    `social_recommendations command`,
}

// socialRecommendationsFunc runs only for an unknown action: Exec stops movies and shows with their removed notice
// before Run, and the code behind them is gone
func socialRecommendationsFunc(cmd *Command, _ ...string) error {
	cmd.common.GenActionsUsage(cmd.Name, []string{consts.Movies, consts.Shows})
	return unknownActionError(cmd.Name, cmd.Options.Action)
}

func init() {
	SocialRecommendationsCmd.Run = socialRecommendationsFunc
}
