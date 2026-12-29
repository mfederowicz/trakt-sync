// Package cfg used for process configuration
package cfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/printer"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/writer"

	"github.com/spf13/afero"
)

// OptionsConfig represents the configuration options for each module
type OptionsConfig struct {
	SearchIDType   []string
	IncludeReplies []string
	CommentType    []string
	SearchType     []string
	SearchField    []string
	Type           []string
	Section        []string
	Period         []string
	Sort           []string
	SortBy         []string
	SortHow        []string
	Format         []string
	Action         []string
	Privacy        []string
	Rating         []int
	Reason         []string
	Reaction       []string
}

// SearchFieldConfig represents the configuration options for search_field depens on type
var SearchFieldConfig = map[string][]string{
	"movie":   {"title", "original_title", "tagline", "overview", "people", "translations", "aliases"},
	"show":    {"title", "original_title", "overview", "people", "translations", "aliases"},
	"episode": {"title", "show_title", "overview"},
	"person":  {"name", "biography"},
	"list":    {"name", "description"},
}

// SearchExactTypes are the search/{type}/exact values from the API contract
var SearchExactTypes = []string{"movie", "show"}

// SearchTrendingTypes are the search/recent_by_id/global/{type} values from the API contract
var SearchTrendingTypes = []string{"movies", "shows", "people"}

// SearchRecentTypes are the search/recent body type values from the API contract
var SearchRecentTypes = []string{"movies", "shows", "people", "lists"}

// SyncAvailableOn are the sync/collection available_on values from the API contract,
// plus plex, which left the contract but the live API still applied on 2026-10-17
var SyncAvailableOn = []string{"digital", "other", "plex"}

// SyncUpNextIntents are the sync/progress/up_next_nitro intent values from the API contract
var SyncUpNextIntents = []string{"all", "continue", "start", "completed"}

// WatchlistHideFilters are the hide filter values of the users watchlist routes from the API contract
var WatchlistHideFilters = []string{"unwatched", "collected", "uncollected", "rated", "unrated", "unreleased", "noreleasedate", "ended", "airing", "unwatchlisted", "listed", "notes", "nonotes"}

// WatchNowFilters are the watchnow media filter values from the API contract
var WatchNowFilters = []string{"favorites", "any", "any_all", "free", "free_all", "subscriptions", "subscriptions_all"}

// SocialActivityTypes are the users/{id}/{type}/activities values from the API contract
var SocialActivityTypes = []string{"friends", "followers", "following"}

// UsersSortPathValues are the {sort} values of the users watchlist / favorites /{type}/{sort} routes
var UsersSortPathValues = []string{"rank", "added", "title", "released", "runtime", "popularity", "percentage", "votes"}

// WatchlistSortPathValues are the {sort} values of the users watchlist /{type}/{sort} routes: every favorites value plus the VIP only for_you and cleanup
var WatchlistSortPathValues = []string{"rank", "added", "title", "released", "runtime", "popularity", "percentage", "votes", "for_you", "cleanup"}

// SettingsSpoilerValues are the browsing.spoilers values of a users/settings update
var SettingsSpoilerValues = []string{"show", "hide"}

// SettingsDarkKnightValues are the browsing.dark_knight values of a users/settings update
var SettingsDarkKnightValues = []string{"true", "false", "auto"}

// DataSyncTypes are the users/syncs/{type} values from the API contract
var DataSyncTypes = []string{"younify", "plex", "import"}

// SmartListSources are the smart list source values from the API contract
var SmartListSources = []string{"trending", "popular", "anticipated", "recommendations", "discover", "watchlist", "library"}

// MovieStatusFilters are the status values of a movie from the API contract, used by the statuses media filter
var MovieStatusFilters = []string{"released", "in production", "post production", "planned", "rumored", "canceled"}

// ShowsCollectionLastActivity are the shows/{id}/progress/collection last_activity values from the API contract
var ShowsCollectionLastActivity = []string{"aired", "collected"}

// ShowsWatchedLastActivity are the shows/{id}/progress/watched last_activity values from the API contract description
var ShowsWatchedLastActivity = []string{"aired", "watched"}

// SmartListItemsSortBy are the smart-lists/{list_id}/items/{type}/{sort_by}/{sort_how} sort_by values from the API contract; added is for watchlist lists
var SmartListItemsSortBy = []string{"rank", "random", "title", "released", "runtime", "percentage", "votes", "imdb_rating", "imdb_votes", "tmdb_rating", "tmdb_votes", "rt_tomatometer", "rt_audience", "metascore", "added"}

// SmartListItemsSortHow are the smart-lists/{list_id}/items/{type}/{sort_by}/{sort_how} sort_how values from the API contract
var SmartListItemsSortHow = []string{"asc", "desc"}

// SmartListItemsTypes are the smart-lists/{list_id}/items/{type}/{sort_by}/{sort_how} type values from the API contract
var SmartListItemsTypes = []string{"all", "movies", "shows"}

// SmartListMediaTypes are the smart list media_type values from the API contract
var SmartListMediaTypes = []string{"movies", "shows", "media"}

// SmartListPeopleOperators are the smart list people_operator values from the API contract
var SmartListPeopleOperators = []string{"and", "or"}

// SmartListPeopleRoles are the smart list people_role values from the API contract
var SmartListPeopleRoles = []string{"any", "cast", "directing", "writing", "producing"}

// SmartListPrivacy are the smart list privacy values from the API contract
var SmartListPrivacy = []string{"public", "private", "friends"}

// hiddenSections are the users/hidden/{section} values from the API contract
var hiddenSections = []string{"calendar", "progress_watched", "progress_collected", "recommendations", "comments", "dropped"}

// ModuleActionConfig represents the configuration options depens on module:action key
var ModuleActionConfig = map[string]OptionsConfig{

	"comments:trending": {
		Type: []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"comments:reaction": {
		Reaction: []string{"like", "dislike", "love", "laugh", "shocked", "bravo", "spoiler"},
	},
	"comments:report": {
		Reason: []string{"spoilers", "language", "abusive", "spam", "bigotry", "political", "offtopic", "support", "duplicate", "too_short", "other"},
	},
	"comments:recent": {
		Type: []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"movies:report": {
		Reason: []string{"duplicate", "remove", "data_refresh", "metadata", "adult", "runtime", "language", "spam", "tmdb", "other"},
	},
	"movies:comments": {
		Type: []string{},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"movies:lists": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"users:watched": {
		Type: []string{"movies", "shows"},
		Sort: []string{},
	},
	"notes:notes": {
		Privacy: []string{"private", "friends", "public"},
	},
	"notes:note": {
		Privacy: []string{"private", "friends", "public"},
	},
	"notes:item": {
		Privacy: []string{"private", "friends", "public"},
	},
	"people:report": {
		Reason: []string{"duplicate", "remove", "data_refresh", "metadata", "adult", "language", "spam", "tmdb", "other"},
	},
	"seasons:report": {
		Reason: []string{"duplicate", "remove", "data_refresh", "metadata", "adult", "runtime", "language", "spam", "tmdb", "other"},
	},
	"episodes:report": {
		Reason: []string{"duplicate", "remove", "data_refresh", "metadata", "adult", "runtime", "language", "spam", "tmdb", "other"},
	},
	"shows:report": {
		Reason: []string{"duplicate", "remove", "data_refresh", "metadata", "adult", "runtime", "language", "spam", "tmdb", "other"},
	},
	"shows:comments": {
		Type: []string{},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"shows:lists": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"shows:collection_progress": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"shows:watched_progress": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"seasons:comments": {
		Type: []string{},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"seasons:lists": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"episodes:comments": {
		Type: []string{},
		Sort: []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
	},
	"episodes:lists": {
		Type: []string{"all", "personal", "official", "watchlists", "favorites"},
		Sort: []string{"popular", "likes", "comments", "items", "added", "updated"},
	},
	"sync:playback": {
		Type: []string{"all", "movies", "episodes"},
		Sort: []string{},
	},
	"sync:get_up_next": {
		SortHow: []string{"asc", "desc"},
	},
	"sync:get_up_next_nitro": {
		SortHow: []string{"asc", "desc"},
	},
	"sync:get_watched_progress": {
		SortHow: []string{"asc", "desc"},
	},
	"sync:get_minimal_collection": {
		Type: []string{"movies", "shows", "episodes"},
	},
	"sync:get_collection": {
		Type: []string{"movies", "shows", "episodes", "media", "seasons"},
	},
	"sync:get_watched": {
		Type: []string{"movies", "shows", "episodes"},
		Sort: []string{},
	},
	"sync:get_history": {
		Type: []string{"movies", "shows", "seasons", "episodes"},
		Sort: []string{},
	},
	"sync:get_ratings": {
		Type:   []string{"movies", "shows", "seasons", "episodes", "all"},
		Rating: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
	},
	"sync:get_watchlist": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		Rating:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"sync:update_watchlist": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"sync:get_favorites": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		Rating:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"sync:update_favorites": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"users:hidden_items": {
		Type:    []string{"movie", "show", "season", "user"},
		Section: hiddenSections,
	},
	"users:add_hidden_items": {
		Section: hiddenSections,
	},
	"users:remove_hidden_items": {
		Section: hiddenSections,
	},
	"users:likes": {
		Type: []string{"comments", "lists"},
	},
	"users:collection": {
		Type: []string{"movies", "shows"},
	},
	"users:comments": {
		Type:           []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		CommentType:    []string{"all", "reviews", "shouts"},
		IncludeReplies: []string{"true", "false", "only"},
	},
	"users:notes": {
		Type: []string{"all", "movies", "shows", "seasons", "episodes", "people", "history", "collection", "ratings"},
	},
	"users:update_list": {
		Privacy: []string{"private", "friends", "public"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"users:delete_list": {
		Privacy: []string{"private", "friends", "public"},
	},
	"users:list_items": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "persons"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"users:list_comments": {
		Type: []string{"movies", "shows", "seasons", "episodes", "persons"},
		Sort: []string{"likes", "replies", "newest", "oldest"},
	},
	"lists:comments": {
		Sort: []string{"likes", "replies", "newest", "oldest"},
	},
	"lists:report": {
		Reason: []string{"duplicate", "remove", "metadata", "adult", "language", "spam", "other"},
	},
	"users:list_report": {
		Reason: []string{"duplicate", "remove", "metadata", "adult", "language", "spam", "other"},
	},
	"users:history": {
		Type: []string{"movies", "shows", "seasons", "episodes"},
	},
	"users:ratings": {
		Type: []string{"movies", "shows", "seasons", "episodes", "all"},
	},
	"users:watchlist": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"users:watchlist_comments": {
		Sort: []string{"likes", "replies", "newest", "oldest"},
	},
	"users:favorites": {
		Type:    []string{"movies", "shows", "seasons", "episodes", "all"},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
	"users:favorites_comments": {
		Sort: []string{"likes", "replies", "newest", "oldest"},
	},
}

// ModuleConfig represents the configuration options for all modules
var ModuleConfig = map[string]OptionsConfig{
	"watchlist": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows", "episodes", "persons"},
		Sort:         []string{"rank", "added", "released", "title"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"collection": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows", "episodes", "persons"},
		Sort:         []string{"rank", "added", "released", "title"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"comments": {
		SearchIDType: []string{},
		SearchType:   []string{},
		CommentType:  []string{"all", "review", "shouts"},
		SearchField:  []string{},
		Type:         []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Sort:         []string{"rank", "added", "released", "title"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},

	"history": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows", "episodes", "persons"},
		Sort:         []string{"rank", "added", "released", "title"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"lists": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows", "episodes", "persons"},
		Sort:         []string{"rank", "added", "released", "title"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"movies": {
		SearchIDType: []string{},
		SearchType:   []string{},
		CommentType:  []string{"all", "review", "shouts"},
		SearchField:  []string{},
		Type:         []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Period:       []string{"all", "daily", "weekly", "monthly"},
		Sort:         []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},

	"people": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows", "episodes", "persons", "all", "personal", "official"},
		Sort:         []string{"rank", "added", "released", "title", "popular", "likes", "comments", "items", "added", "updated"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"search": {
		SearchIDType: []string{"trakt", "imdb", "tmdb", "tvdb"},
		SearchType:   []string{"movie", "show", "episode", "person", "list"},
		SearchField:  []string{"title", "aliases", "biography", "description", "episode", "name", "overview", "people", "show", "tagline", "translations"},
		Type:         []string{"movies", "shows", "episodes", "persons", "all", "personal", "official"},
		Sort:         []string{"rank", "added", "released", "title", "popular", "likes", "comments", "items", "added", "updated"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"shows": {
		SearchIDType: []string{},
		SearchType:   []string{},
		CommentType:  []string{"all", "review", "shouts"},
		SearchField:  []string{},
		Type:         []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Period:       []string{"all", "daily", "weekly", "monthly"},
		Sort:         []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"seasons": {
		SearchIDType: []string{},
		SearchType:   []string{},
		CommentType:  []string{"all", "review", "shouts"},
		SearchField:  []string{},
		Type:         []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Period:       []string{"all", "daily", "weekly", "monthly"},
		Sort:         []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},
	"episodes": {
		SearchIDType: []string{},
		SearchType:   []string{},
		CommentType:  []string{"all", "review", "shouts"},
		SearchField:  []string{},
		Type:         []string{"all", "movies", "shows", "seasons", "episodes", "lists"},
		Period:       []string{"all", "daily", "weekly", "monthly"},
		Sort:         []string{"newest", "oldest", "likes", "replies", "highest", "lowest", "plays"},
		Format:       []string{"imdb", "tmdb", "tvdb", "tvrage", "trakt"},
		Action:       []string{},
	},

	"users": {
		SearchIDType: []string{},
		SearchType:   []string{},
		SearchField:  []string{},
		Type:         []string{"movies", "shows"},
		Sort:         []string{},
		Format:       []string{},
		Action:       []string{},
	},
	"notes": {
		Privacy: []string{"private", "friends", "public"},
	},

	"sync": {
		Type:    []string{"all", "movies", "shows"},
		Rating:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		SortHow: []string{"asc", "desc"},
		SortBy: []string{"rank", "added", "title", "released", "runtime", "popularity",
			"random", "percentage", "imdb_rating", "tmdb_rating", "rt_tomatometer",
			"rt_audience", "metascore", "votes", "imdb_votes", "tmdb_votes", "my_rating",
			"watched", "collected"},
	},
}

// ValidateConfig validates if the provided configuration is allowed for the given module
func ValidateConfig(module string, config OptionsConfig) bool {
	allowedConfig := ModuleConfig[module]
	return isSubset(config.Type, allowedConfig.Type) &&
		isSubset(config.Sort, allowedConfig.Sort) &&
		isSubset(config.SortHow, allowedConfig.SortHow) &&
		isSubset(config.SortBy, allowedConfig.SortBy) &&
		isSubset(config.Format, allowedConfig.Format)
}

// isSubset checks if slice a is a subset of slice b
func isSubset(a, b []string) bool {
	set := map[string]bool{}
	for _, item := range b {
		set[item] = true
	}
	for _, item := range a {
		if !set[item] {
			return false
		}
	}
	return true
}

// SyncOptionsFromFlags reads options from user flags
func SyncOptionsFromFlags(fs afero.Fs, config *Config, flagMap map[string]string) (str.Options, error) {
	cfg, err := MergeConfigs(DefaultConfig(), config, flagMap)

	if err != nil {
		return str.Options{}, fmt.Errorf("error sync options from flags: %w", err)
	}

	return OptionsFromConfig(fs, cfg)
}

// OptionsFromConfig reads options from config file
func OptionsFromConfig(fs afero.Fs, config *Config) (str.Options, error) {
	options := &str.Options{}
	options.Verbose = config.Verbose
	options.Type = config.Type
	options.SearchType = config.SearchType
	options.SearchField = config.SearchField
	options.Module = config.Module
	options.Output = config.Output
	options.Format = config.Format
	options.List = config.List
	options.UserName = config.UserName
	options.ID = config.ID
	options.PerPage = config.PerPage
	options.Sort = config.Sort
	options.Action = config.Action
	options.PagesLimit = config.PagesLimit
	options.IgnoreCollected = string(config.IgnoreCollected)
	options.IgnoreWatched = string(config.IgnoreWatched)
	options.IgnoreWatchlisted = string(config.IgnoreWatchlisted)
	options.WatchWindow = config.WatchWindow

	token, err := readTokenFromFile(fs, config.TokenPath)
	if err != nil {
		return str.Options{}, fmt.Errorf("error reading token:%w", err)
	}

	settings, err := readUserSettingsFromFile(fs, config.SettingsPath)
	if err != nil {
		return str.Options{}, fmt.Errorf("error reading user settings:%w", err)
	}
	if len(token.AccessToken) == consts.ZeroValue && len(config.ClientID) == consts.ZeroValue {
		return str.Options{}, errors.New("no valid Authorization header")
	}

	// Check if the provided module exists in ModuleConfig
	moduleConfig, ok := ModuleConfig[options.Module]
	if !ok {
		options.Module = "history"
		moduleConfig = ModuleConfig[options.Module]
		printer.Println("Forcing module to history")
	}

	// Check if the provided type is valid for the selected module
	if !IsValidConfigType(moduleConfig.Type, options.Type) {
		return str.Options{}, fmt.Errorf("type '%s' is not valid for module '%s'", options.Type, options.Module)
	}
	options = optionsFromModuleConfig(moduleConfig, options)
	options.Token = *token
	options.UserSettings = *settings
	options.Timezone = timezoneFromConfig(options, config)

	options.Output = optionsFromConfigOutput(options)

	return *options, nil
}

func timezoneFromConfig(options *str.Options, config *Config) string {
	if options.UserSettings.Account == nil {
		return config.Timezone
	}

	return *options.UserSettings.Account.Timezone
}

func optionsFromModuleConfig(moduleConfig OptionsConfig, options *str.Options) *str.Options {
	if !IsValidConfigType(moduleConfig.Format, options.Format) {
		options.Format = "imdb"
		printer.Println("Forcing format to imdb")
	}

	if !IsValidConfigType(moduleConfig.Sort, options.Sort) {
		options.Sort = "rank"
		printer.Println("Forcing sort to rank")
	}

	if options.Type == "episodes" && options.Format == "imdb" {
		options.Format = "tmdb"
		printer.Println("Forcing format to tmdb for type episode")
	}
	return options
}

func optionsFromConfigOutput(options *str.Options) string {
	if len(options.Output) == consts.ZeroValue && options.Module == "lists" {
		options.Output = fmt.Sprintf("export_%s_%s.json", options.Module, options.Type)
	}

	if len(options.Output) == consts.ZeroValue && options.Module == "people" {
		options.Output = fmt.Sprintf("export_%s_%s.json", options.Module, options.Action)
	}

	if len(options.Output) == consts.ZeroValue {
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Type, options.Module)
	}

	return options.Output
}

// IsValidConfigType checks if the provided type is valid for the module
func IsValidConfigType(allowedTypes []string, userType string) bool {
	if len(userType) == consts.ZeroValue {
		return true
	}
	return slices.Contains(allowedTypes, userType)
}

// IsValidConfigTypeSlice checks if all elements of userElements are in allowedElements,
// considering the counts of each element.
func IsValidConfigTypeSlice(allowedElements []string, userElements str.Slice) bool {
	if len(userElements) == consts.ZeroValue {
		return true
	}

	// Create a map to count occurrences of each element in allowedElements.
	mainCount := map[string]int{}
	for _, element := range allowedElements {
		mainCount[element]++
	}

	// Create a map to count occurrences of each element in userElements.
	subCount := map[string]int{}
	for _, element := range userElements {
		subCount[element]++
	}

	// Check if allowedElements contains all elements of userElements with the required counts.
	for element, count := range subCount {
		if mainCount[element] < count {
			return false
		}
	}

	return true
}

// ReadTokenFromFile reads the token from the specified file
func readTokenFromFile(fs afero.Fs, filePath string) (*str.Token, error) {
	check, _ := afero.Exists(fs, filePath)
	if check == false {
		genDefaultToken(filePath)
	}

	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, err
	}

	var token str.Token
	if err := json.Unmarshal(data, &token); err != nil {
		genDefaultToken(filePath)
		data, _ := afero.ReadFile(fs, filePath)
		json.Unmarshal(data, &token)
	}

	return &token, nil
}

func genDefaultToken(filePath string) {
	var token str.Token
	token.CreatedAt = time.Now().Add(-24 * time.Hour).Unix()
	// a failed encode or write surfaces as a read error in readTokenFromFile
	_ = writer.WritePrivateJSON(filePath, token)
}

// readUserSettingsFromFile reads the user settings from the specified file
func readUserSettingsFromFile(fs afero.Fs, filePath string) (*str.UserSettings, error) {
	check, _ := afero.Exists(fs, filePath)
	if check == false {
		genDefaultSettings(filePath)
	}

	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, err
	}

	var settings str.UserSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		genDefaultSettings(filePath)
		data, _ := afero.ReadFile(fs, filePath)
		json.Unmarshal(data, &settings)
	}

	return &settings, nil
}

func genDefaultSettings(filePath string) {
	var settings str.UserSettings
	a := &str.UserAccount{}
	tz := "UTC"
	a.Timezone = &tz
	settings.Account = a
	// a failed encode or write surfaces as a read error in readUserSettingsFromFile
	_ = writer.WritePrivateJSON(filePath, settings)
}

// GetOptionTime config Time depends on Module name
func GetOptionTime(options *str.Options) string {
	switch options.Module {
	case "history":
		options.Time = "watched_at"
	case "watchlist", "collection":
		options.Time = "listed_at"
	default:
		if options.UserName != "" {
			options.Time = "listed_at"
		}
	}
	return options.Time
}

// GetOutputForModule generates output value depends on module name
func GetOutputForModule(options *str.Options) string {
	allOutputs := map[string]string{
		consts.Calendars:             getOutputForModuleCalendars(options),
		consts.Certifications:        getOutputForModuleCertifications(options),
		consts.Comments:              getOutputForModuleComments(options),
		consts.Countries:             getOutputForModuleCountries(options),
		consts.Genres:                getOutputForModuleGenres(options),
		consts.Languages:             getOutputForModuleLanguages(options),
		consts.Search:                getOutputForModuleSearch(options),
		consts.Shows:                 getOutputForModuleShows(options),
		consts.Seasons:               getOutputForModuleSeasons(options),
		consts.Episodes:              getOutputForModuleEpisodes(options),
		consts.Users:                 getOutputForModuleUsers(options),
		consts.Lists:                 getOutputForModuleLists(options),
		consts.Media:                 getOutputForModuleMedia(options),
		consts.Movies:                getOutputForModuleMovies(options),
		consts.Networks:              getOutputForModuleNetworks(options),
		consts.Notes:                 getOutputForModuleNotes(options),
		consts.Recommendations:       getOutputForModuleRecommendations(options),
		consts.Sync:                  getOutputForModuleSync(options),
		consts.SmartLists:            getOutputForModuleSmartLists(options),
		consts.SocialRecommendations: getOutputForModuleSocialRecommendations(options),
		consts.Team:                  getOutputForModuleTeam(options),
		consts.WatchNow:              getOutputForModuleWatchNow(options),
		consts.Younify:               getOutputForModuleYounify(options),
	}

	if output, found := allOutputs[options.Module]; found {
		return output
	}
	return fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Type, options.Format)
}

func getOutputForModuleSync(options *str.Options) string {
	switch options.Action {
	case consts.UpdateWatchlist, consts.UpdateFavorites:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.GetWatchlist:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.Watchlist, options.Type)
	case consts.GetFavorites:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.Favorites, options.Type)
	case consts.GetRatings:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.Ratings, options.Type)
	case consts.GetHistory:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.History, options.Type)
	case consts.GetWatched:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.Watched, options.Type)
	case consts.GetCollection:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.Collection, options.Type)
	case consts.GetUpNext:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, consts.UpNext)
	case consts.GetUpNextNitro:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, consts.UpNextNitro)
	case consts.GetWatchedProgress:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, consts.WatchedProgress)
	case consts.GetMinimalCollection:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, consts.MinimalCollection, options.Type)
	case consts.LastActivities, consts.Playback, consts.AddToCollection, consts.RemoveFromCollection:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.AddToHistory, consts.RemoveFromHistory, consts.AddToRatings, consts.RemoveFromRatings,
		consts.AddToWatchlist, consts.RemoveFromWatchlist, consts.ReorderWatchlist,
		consts.AddToFavorites, consts.RemoveFromFavorites, consts.ReorderFavorites:
		options.Output = fmt.Sprintf(consts.DefaultResultsFormat, options.Module, options.Action)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleRecommendations(options *str.Options) string {
	switch options.Action {
	case consts.Movies, consts.Shows:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	}
	return options.Output
}

func getOutputForModuleNotes(options *str.Options) string {
	return fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
}

func getOutputForModuleNetworks(options *str.Options) string {
	switch options.Action {
	case consts.Lists:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleMedia(options *str.Options) string {
	return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
}

func getOutputForModuleSmartLists(options *str.Options) string {
	if options.Action == consts.Templates {
		return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	}
	return fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
}

func getOutputForModuleSocialRecommendations(options *str.Options) string {
	return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
}

func getOutputForModuleTeam(options *str.Options) string {
	return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
}

func getOutputForModuleYounify(options *str.Options) string {
	if options.Action == consts.Connect {
		return fmt.Sprintf(consts.DefaultExportResultsFormat, options.Module, options.Action)
	}
	return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
}

func getOutputForModuleWatchNow(options *str.Options) string {
	if len(options.Country) > consts.ZeroValue {
		return fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Country)
	}
	return fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
}

func getOutputForModuleMovies(options *str.Options) string {
	switch options.Action {
	case consts.Trending, consts.Popular, consts.Anticipated, consts.AnticipatedRecs, consts.Boxoffice, consts.Updates, consts.UpdatedIDs, consts.Hot:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.Favorited, consts.Played, consts.Watched, consts.Collected, consts.Streaming:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Period)
	case consts.Summary, consts.Aliases, consts.Releases, consts.Translations, consts.Comments, consts.Lists, consts.People, consts.Ratings, consts.Related, consts.Stats, consts.Studios, consts.Watching, consts.Videos, consts.Sentiments,
		consts.WatchNow, consts.JustwatchLinks:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleShows(options *str.Options) string {
	switch options.Action {
	case consts.Trending, consts.Popular, consts.Anticipated, consts.AnticipatedRecs, consts.Boxoffice, consts.Updates, consts.UpdatedIDs:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.Favorited, consts.Played, consts.Watched, consts.Collected:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Period)
	case consts.Summary, consts.Aliases, consts.Releases, consts.Translations,
		consts.Comments, consts.Lists, consts.CollectionProgress, consts.WatchedProgress,
		consts.People, consts.Ratings, consts.Related, consts.Stats, consts.Studios,
		consts.Watching, consts.Videos, consts.NextEpisode, consts.LastEpisode, consts.Sentiments,
		consts.WatchNow, consts.JustwatchLinks:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleSeasons(options *str.Options) string {
	switch options.Action {
	case consts.Summary, consts.Season, consts.Episodes, consts.Translations,
		consts.Comments, consts.Lists, consts.People, consts.Ratings, consts.Related, consts.Stats,
		consts.Watching, consts.Videos, consts.WatchNow, consts.JustwatchLinks:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleEpisodes(options *str.Options) string {
	switch options.Action {
	case consts.Summary, consts.Season, consts.Episodes, consts.Translations,
		consts.Comments, consts.Lists, consts.People, consts.Ratings, consts.Related, consts.Stats,
		consts.Watching, consts.Videos, consts.WatchNow, consts.JustwatchLinks:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.InternalID)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleLanguages(options *str.Options) string {
	switch options.Type {
	case consts.Movies, consts.Shows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Type)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}

	return options.Output
}

func getOutputForModuleGenres(options *str.Options) string {
	switch options.Type {
	case consts.Movies, consts.Shows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Type)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}

	return options.Output
}

func getOutputForModuleCountries(options *str.Options) string {
	switch options.Type {
	case consts.Movies, consts.Shows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Type)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}

	return options.Output
}

func getOutputForModuleLists(options *str.Options) string {
	switch options.Action {
	case consts.Trending, consts.Popular:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Action)
		if len(options.Type) > consts.ZeroValue {
			options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Type)
		}
	case consts.List:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringString, "trakt_", options.InternalID),
		)

	case consts.Likes:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringString, "likes_trakt_", options.InternalID),
		)
	case consts.Items:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringString, "items_trakt_", options.InternalID),
		)
	case consts.Comments:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringString, "comments_trakt_", options.InternalID),
		)

	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleUsers(options *str.Options) string {
	switch options.Action {
	case consts.ListComments:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strings.ReplaceAll(options.Sort, consts.CommaString, consts.EmptyString))
	case consts.Watched:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strings.ReplaceAll(options.Type, consts.CommaString, consts.EmptyString))
	case consts.Stats, consts.Collaborations, consts.SmartLists, consts.SmartListDrafts:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Action)
	case consts.SmartList, consts.SmartListDraft:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.ID)
	case consts.CommentReactions:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.DataSyncs:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
		if len(options.Type) > consts.ZeroValue {
			options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Type)
		}
	case consts.DataSync, consts.DataSyncPaused, consts.DataSyncSkipped, consts.PlexServer:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.ID)
	case consts.PlexSettings, consts.PlexServers:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Action)
	case consts.PlexConnect:
		options.Output = fmt.Sprintf(consts.DefaultExportResultsFormat, options.Module, options.Action)
	case consts.Activities:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, options.Type)
	case consts.MonthInReview:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, fmt.Sprintf(consts.YearMonthFormat, options.Year, options.Month))
	case consts.YearInReview, consts.YearInReviewPersona:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat3, options.Module, options.Action, strconv.Itoa(options.Year))
	case consts.List:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringString, "list_trakt_", options.ID),
		)
	case consts.Lists:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strings.ReplaceAll(options.Type, consts.CommaString, consts.EmptyString))
	case consts.SavedFilters, consts.Collection, consts.Comments, consts.Notes:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strings.ReplaceAll(options.Type, consts.CommaString, consts.EmptyString))
	case consts.HiddenItems:
		strType := strings.ReplaceAll(options.Type, consts.CommaString, consts.EmptyString)
		strSection := strings.ReplaceAll(options.Section, consts.CommaString, consts.EmptyString)
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strType+"_"+strSection)
	case consts.Settings, consts.Profile, consts.Likes, consts.FollowingRequests, consts.FollowerRequests,
		consts.ListLikes, consts.ListItems, consts.Follow, consts.BlockedUsers, consts.Followers, consts.Following,
		consts.FollowingPeople, consts.FollowingPeopleTitles, consts.Friends, consts.History, consts.Ratings, consts.Watchlist, consts.WatchlistComments, consts.Favorites,
		consts.FavoritesComments:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Action)
	case consts.AddList, consts.ReorderLists, consts.AddListItems, consts.RemoveListItems, consts.ReorderListItems,
		consts.AddHiddenItems, consts.RemoveHiddenItems, consts.AddSmartList, consts.AddSavedFilters, consts.ConvertToSmartList:
		options.Output = fmt.Sprintf(consts.DefaultResultsFormat, options.Module, options.Action)
	case consts.UpdateList, consts.Watching, consts.UpdateSmartList:
		options.Output = fmt.Sprintf(consts.DefaultExportResultsFormat, options.Module, options.Action)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}

func getOutputForModuleSearch(options *str.Options) string {
	switch options.Action {
	case consts.TextQuery:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			consts.Query,
			strings.ReplaceAll(options.Type, consts.CommaString, consts.EmptyString))
	case consts.IDLookup:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			consts.Lookup,
			strings.ReplaceAll(options.SearchIDType, consts.CommaString, consts.EmptyString))
	case consts.ExactQuery, consts.Trending:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			options.Action,
			strings.ReplaceAll(options.SearchType.String(), consts.CommaString, consts.EmptyString))
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}

	return options.Output
}

func getOutputForModuleCalendars(options *str.Options) string {
	switch options.Action {
	case consts.MyShows, consts.AllShows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"shows",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyNewShows, consts.AllNewShows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"new_shows",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MySeasonPremieres, consts.AllSeasonPremieres:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"season_premieres",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyFinales, consts.AllFinales:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"finales",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyMovies, consts.AllMovies:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"movies",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyDvd, consts.AllDvd:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"dvd",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyMedia, consts.AllMedia:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"media",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.MyStreaming, consts.AllStreaming:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"streaming",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.HotReleases:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"hot_releases",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.HotPremieres:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"hot_premieres",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.HotNewShows:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"hot_new_shows",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))
	case consts.HotFinales:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat3,
			options.Module,
			"hot_finales",
			strings.ReplaceAll(options.StartDate, "-", "")+"_"+strconv.Itoa(options.Days))

	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}
	return options.Output
}

func getOutputForModuleCertifications(options *str.Options) string {
	switch options.Type {
	case "movies", "shows":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			options.Type)
	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat1, options.Module)
	}

	return options.Output
}

func getOutputForModuleComments(options *str.Options) string {
	switch options.Action {
	case "comment":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "comment_", options.CommentID),
		)
	case "replies":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "replies_", options.CommentID),
		)
	case "item":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "item_", options.CommentID),
		)
	case "likes":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "likes_", options.CommentID),
		)
	case consts.Reactions:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "reactions_", options.CommentID),
		)
	case consts.ReactionsSummary:
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			fmt.Sprintf(consts.StringDigit, "reactions_summary_", options.CommentID),
		)
	case "trending":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			consts.Trending,
		)
	case "recent":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			consts.Recent,
		)
	case "updates":
		options.Output = fmt.Sprintf(
			consts.DefaultOutputFormat2,
			options.Module,
			consts.Updates,
		)

	default:
		options.Output = fmt.Sprintf(consts.DefaultOutputFormat2, options.Module, options.Type)
	}

	return options.Output
}
