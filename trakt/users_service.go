package trakt

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// UsersService  handles communication with the users related
// methods of the Trakt API.
//
// Methods that take a user (or id) path segment accept an empty string for the authenticated
// user (the API's "me"), except Follow, Unfollow, Block, Unblock and Report, which act on another user.
type UsersService Service

// userOrMe returns user, or the API's "me" alias for the authenticated user when user is empty.
func userOrMe(user string) string {
	if user == consts.EmptyString {
		return consts.Me
	}
	return user
}

// GetListItemsByType Get the items of one type on a personal list, unsorted (see GetListItems for sorting).
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListItemsAll
func (u *UsersService) GetListItemsByType(ctx context.Context, id string, listID string, t string) ([]*str.UserListItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/lists/%s/items/%s", userOrMe(id), listID, t)
	u.client.debug("personal list url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	lists := []*str.UserListItem{}
	resp, err := u.client.Do(ctx, req, &lists)

	if err != nil {
		u.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return lists, resp, nil
}

// GetUsersPersonalLists Returns all personal lists for a user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsPersonal
func (u *UsersService) GetUsersPersonalLists(ctx context.Context, id string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/lists", userOrMe(id))
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	lists := []*str.PersonalList{}
	resp, err := u.client.Do(ctx, req, &lists)

	if err != nil {
		u.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return lists, resp, nil
}

// GetUserProfile Get a user's profile information.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersProfile
func (u *UsersService) GetUserProfile(ctx context.Context, id string) (*str.UserProfile, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s", userOrMe(id))

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	profile := new(str.UserProfile)
	resp, err := u.client.Do(ctx, req, &profile)

	if err != nil {
		return nil, resp, err
	}

	return profile, resp, nil
}

// GetSavedFilters Get all saved filters a users has created.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-12-11; the live API answers 410 saved_filters_retired (checked 2026-12-07).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) GetSavedFilters(_ context.Context, _ string) ([]*str.SavedFilter, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "users/saved_filters/{section}")
}

// GetStats Returns stats about the movies, shows, and episodes a user has watched, collected, and rated.
// Stats are for VIP users only; for a non-VIP user Trakt sends placeholder zeros for now.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersStats
func (u *UsersService) GetStats(ctx context.Context, id string) (*str.UserStats, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/stats", userOrMe(id))

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	stats := new(str.UserStats)
	resp, err := u.client.Do(ctx, req, &stats)

	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetWatched Returns all movies or shows a user has watched sorted by most plays.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchedTyped
func (u *UsersService) GetWatched(ctx context.Context, id string, watchType string, opts *uri.ListOptions) ([]*str.UserWatched, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/watched/%s", userOrMe(id), watchType)

	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	watched := []*str.UserWatched{}
	resp, err := u.client.Do(ctx, req, &watched)

	if err != nil {
		return nil, resp, err
	}

	return watched, resp, nil
}

// GetSettings Get the user's settings so you can align your app's experience with what they're used to on the trakt website.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSettings
func (u *UsersService) GetSettings(ctx context.Context) (*str.UserSettings, *str.Response, error) {
	url := "users/settings"
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	settings := new(str.UserSettings)
	resp, err := u.client.Do(ctx, req, &settings)

	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// GetPendingFollowingRequests List a user's pending following requests that they're waiting for the other user's to approve.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersRequestsFollowing
func (u *UsersService) GetPendingFollowingRequests(ctx context.Context, options *uri.ListOptions) ([]*str.FollowRequest, *str.Response, error) {
	url, err := uri.AddQuery("users/requests/following", options)
	if err != nil {
		return nil, nil, err
	}

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	requests := []*str.FollowRequest{}
	resp, err := u.client.Do(ctx, req, &requests)

	if err != nil {
		return nil, resp, err
	}

	return requests, resp, nil
}

// GetFollowRequests List a user's pending follow requests so they can either approve or deny them.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersRequestsFollow
func (u *UsersService) GetFollowRequests(ctx context.Context, options *uri.ListOptions) ([]*str.FollowRequest, *str.Response, error) {
	url, err := uri.AddQuery("users/requests", options)
	if err != nil {
		return nil, nil, err
	}

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	requests := []*str.FollowRequest{}
	resp, err := u.client.Do(ctx, req, &requests)

	if err != nil {
		return nil, resp, err
	}

	return requests, resp, nil
}

// ApproveFollowRequest Approve a follower using the id of the request.
// If the id is not found, was already approved, or was already denied, a 404 error will be returned.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersRequestsApprove
func (u *UsersService) ApproveFollowRequest(ctx context.Context, request int) (*str.FollowRequest, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/requests/%d", request)

	u.client.debug("approve follower")
	req, err := u.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, nil, err
	}

	fr := new(str.FollowRequest)
	resp, err := u.client.Do(ctx, req, fr)
	if err != nil {
		return fr, resp, err
	}

	return fr, resp, nil
}

// DenyFollowRequest Deny a follower using the id of the request.
// If the id is not found, was already approved, or was already denied, a 404 error will be returned.
func (u *UsersService) DenyFollowRequest(ctx context.Context, request int) (*str.FollowRequest, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/requests/%d", request)

	u.client.debug("deny follower")
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, nil, err
	}

	fr := new(str.FollowRequest)
	resp, err := u.client.Do(ctx, req, fr)
	if err != nil {
		return fr, resp, err
	}

	return fr, resp, nil
}

// GetHiddenItems Get hidden items for a section. This will return an array of
// standard media objects. You can optionally limit the type of results to return..
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersHiddenGetBySection
func (u *UsersService) GetHiddenItems(ctx context.Context, section string, opts *uri.ListOptions) ([]*str.HiddenItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/hidden/%s", section)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.HiddenItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// AddHiddenItems Hide items for a specific section. Here's what type of items
// can hidden for each section. You can optionally specify the
// hidden_at date for each item.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersHiddenAdd
func (u *UsersService) AddHiddenItems(ctx context.Context, items *str.HistoryItems, section string) (*str.AddResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/hidden/%s", section)
	u.client.debug("add hidden items")
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.AddResult)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return result, resp, err
	}

	return result, resp, nil
}

// RemoveHiddenItems Unhide items for a specific section. Here's what type of items can unhidden for each section.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersHiddenRemoveSection
func (u *UsersService) RemoveHiddenItems(ctx context.Context, items *str.HistoryItems, section string) (*str.RemoveResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/hidden/%s/remove", section)
	u.client.debug("remove hidden items")
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.RemoveResult)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return result, resp, err
	}

	return result, resp, nil
}

// GetProfile Get a user's profile information. If the user is private,
// info will only be returned if you send OAuth and are either that user
// or an approved follower. Adding ?extended=vip will return some additional VIP related fields
// so you can display the user's Trakt VIP status and year count.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersProfile
func (u *UsersService) GetProfile(ctx context.Context, s string) (*str.UserProfile, *str.Response, error) {
	url := fmt.Sprintf("users/%s", s)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	profile := new(str.UserProfile)
	resp, err := u.client.Do(ctx, req, &profile)

	if err != nil {
		return nil, resp, err
	}

	return profile, resp, nil
}

// GetLikes Get items a user likes. This will return an array of standard media objects.
// You can optionally limit the type of results to return.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersLikes
func (u *UsersService) GetLikes(ctx context.Context, user string, stype string, opts *uri.ListOptions) ([]*str.UserLike, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/likes/%s", userOrMe(user), stype)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.UserLike{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetListLikes Returns all users who liked a list.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListLikes
func (u *UsersService) GetListLikes(ctx context.Context, user string, listID string, opts *uri.ListOptions) ([]*str.UserLike, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/likes", userOrMe(user), listID)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.UserLike{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetCollection Get all collected items in a user's collection.
// A collected item indicates availability to watch digitally or on physical media.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersCollection
func (u *UsersService) GetCollection(ctx context.Context, user string, stype string, opts *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/collection/%s", userOrMe(user), stype)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.ExportlistItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetComments Returns the most recently written comments for the user.
// You can optionally filter by the comment_type and media type to limit what gets returned.
// By default, only top level comments are returned. Set ?include_replies=true to return
// replies in addition to top level comments. Set ?include_replies=only to return only
// replies and no top level comments.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersComments
func (u *UsersService) GetComments(ctx context.Context, user string, commentType string, strType string, opts *uri.ListOptions) ([]*str.CommentItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/comments/%s/%s", userOrMe(user), commentType, strType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.CommentItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetNotes Returns the most recently notes for the user.
// You can optionally filter by media type to limit what gets returned.
// Use the attached_to info to know what the note is actually added to.
// Media items like movie, show, season, episode, or person are straightforward,
// but history will need to be mapped to that specific play in their watched history
// since they might have multiple plays. Since collection and rating is a 1:1 association,
// you can assume the note is attached to the media item in the type field that has been collected or rated.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersNotes
func (u *UsersService) GetNotes(ctx context.Context, user string, strType string, opts *uri.ListOptions) ([]*str.NotesItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/notes/%s", userOrMe(user), strType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.NotesItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// AddPersonalList Create a new personal list. The name is the only required field, but the other info is recommended to ask for.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsCreate
func (u *UsersService) AddPersonalList(ctx context.Context, user string, list *str.PersonalList) (*str.PersonalList, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists", userOrMe(user))
	u.client.debug("create new personal list")
	req, err := u.client.NewRequest(http.MethodPost, url, list)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.PersonalList)
	resp, err := u.client.Do(ctx, req, result)

	if err != nil {
		return result, resp, err
	}

	return result, resp, nil
}

// ReorderLists Reorder all lists by sending the updated rank of list ids. Use the /users/:id/lists method to get all list ids.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsReorder
func (u *UsersService) ReorderLists(ctx context.Context, user string, items *str.ItemsToReorder) (*str.ReorderResults, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/reorder", userOrMe(user))
	u.client.debug("reorder user lists")
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.ReorderResults)
	resp, err := u.client.Do(ctx, req, result)

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetCollaborations Returns all lists a user can collaborate on.
// This gives full access to add, remove, and re-order list items.
// It essentially works just like a list owned by the user, just make sure to
// use the correct list owner user when building the API URLs.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsCollaborations
func (u *UsersService) GetCollaborations(ctx context.Context, user string, opts *uri.ListOptions) ([]*str.PersonalList, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/collaborations", userOrMe(user))
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.PersonalList{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetList Returns a single personal list. Use the /users/:id/lists/:list_id/items method to get the actual items this list contains.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListSummary
func (u *UsersService) GetList(ctx context.Context, user string, listID string, opts *uri.ListOptions) (*str.PersonalList, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s", userOrMe(user), listID)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	item := new(str.PersonalList)
	resp, err := u.client.Do(ctx, req, &item)

	if err != nil {
		return nil, resp, err
	}

	return item, resp, nil
}

// UpdateList Update a personal list by sending 1 or more parameters.
// If you update the list name, the original slug will still be retained
// so existing references to this list won't break.
// API docs: https://developer.trakt.tv/?section=reference&operation=putUsersListsListUpdate
func (u *UsersService) UpdateList(ctx context.Context, user string, listID string, update *str.PersonalList) (*str.PersonalList, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPut, url, update)
	if err != nil {
		return nil, nil, err
	}

	item := new(str.PersonalList)
	resp, err := u.client.Do(ctx, req, &item)

	if err != nil {
		return nil, resp, err
	}

	return item, resp, nil
}

// DeleteList Remove a personal list and all items it contains.
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersListsListDelete
func (u *UsersService) DeleteList(ctx context.Context, user string, listID string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := u.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// RemoveListLike Remove a like on a list.
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersListsListUnlike
func (u *UsersService) RemoveListLike(ctx context.Context, user string, listID string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/like", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := u.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// LikeList Votes help determine popular lists. Only one like is allowed per list per user.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListLike
func (u *UsersService) LikeList(ctx context.Context, user string, listID string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/like", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := u.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetListItems Get all items on a personal list. Items can be a movie, show, season, episode, or person.
// You can optionally specify the type parameter with a single value or comma delimited string for multiple item types.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListItemsTypedSorted
func (u *UsersService) GetListItems(ctx context.Context, user string, listID string, strType string, sortBy string, sortHow string, options *uri.ListOptions) ([]*str.UserListItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/items/%s/%s/%s", userOrMe(user), listID, strType, sortBy, sortHow)
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.UserListItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// AddListItems Add one or more items to a personal list. Items can be movies, shows, seasons, episodes, or people.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListAdd
func (u *UsersService) AddListItems(ctx context.Context, user string, listID string, items *str.HistoryItems) (*str.AddResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/items", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.AddResult)
	resp, err := u.client.Do(ctx, req, &result)

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// RemoveListItems Remove one or more items from a personal list.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListRemove
func (u *UsersService) RemoveListItems(ctx context.Context, user string, listID string, items *str.HistoryItems) (*str.RemoveResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/items/remove", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.RemoveResult)
	resp, err := u.client.Do(ctx, req, &result)

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// ReorderListItems Reorder all items on a list by sending the updated rank of list item ids.
// Use the /users/:id/lists/:list_id/items method to get all list item ids.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListReorderItems
func (u *UsersService) ReorderListItems(ctx context.Context, user string, listID string, items *str.ItemsToReorder) (*str.ReorderResults, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/items/reorder", userOrMe(user), listID)
	u.client.debug("reorder list items")
	req, err := u.client.NewRequest(http.MethodPost, url, items)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.ReorderResults)
	resp, err := u.client.Do(ctx, req, result)

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// UpdateListItem Update the notes on a single list item.
// API docs: https://developer.trakt.tv/?section=reference&operation=putUsersListsListUpdateItem
func (u *UsersService) UpdateListItem(ctx context.Context, user string, listID string, listItemID int, item *str.PersonalListItem) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/items/%d", userOrMe(user), listID, listItemID)
	u.client.debug("update list item")
	req, err := u.client.NewRequest(http.MethodPut, url, item)
	if err != nil {
		return nil, err
	}

	result := new(str.PersonalListItem)
	resp, err := u.client.Do(ctx, req, result)

	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetListComments Returns all top level comments for a list.
// An empty sort leaves the segment out and Trakt sorts by newest; other sorts are oldest, likes and replies.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListComments
func (u *UsersService) GetListComments(ctx context.Context, user string, listID string, sort string, options *uri.ListOptions) ([]*str.ListComment, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/comments", userOrMe(user), listID)
	if len(sort) > consts.ZeroValue {
		url = fmt.Sprintf("%s/%s", url, sort)
	}
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.ListComment{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// ReportList Report a user's list for moderator review.
// Send a reason and optional message with additional context.
// A user can only have one pending report per list.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListReport
func (u *UsersService) ReportList(ctx context.Context, user string, listID string, report *str.ListReport) (*str.ListReportResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/lists/%s/report", userOrMe(user), listID)
	u.client.debug("list report")
	req, err := u.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.ListReportResult)
	resp, err := u.client.Do(ctx, req, &result)

	if err != nil {
		return result, resp, err
	}

	return result, resp, nil
}

// Follow If the user has a private profile, the follow request will require approval (approved_at will be null).
// If a user is public, they will be followed immediately (approved_at will have a date).
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersFollow
func (u *UsersService) Follow(ctx context.Context, user string) (*str.FollowResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/follow", user)
	u.client.debug("follow user")
	req, err := u.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.FollowResult)
	resp, err := u.client.Do(ctx, req, &result)

	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// Unfollow Unfollow someone you already follow..
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersUnfollow
func (u *UsersService) Unfollow(ctx context.Context, user string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/follow", user)
	u.client.debug("unfollow user")
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.client.Do(ctx, req, nil)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetBlockedUsers Returns all users you have blocked, including when each user was blocked.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersBlocked
func (u *UsersService) GetBlockedUsers(ctx context.Context, options *uri.ListOptions) ([]*str.UserBlocked, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/blocked")
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.UserBlocked{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// Block Block a user. If they are already following you, they will be removed from your followers.
// Any pending follow request from this user will be blocked, preventing them
// from following you in the future until you unblock them.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersBlock
func (u *UsersService) Block(ctx context.Context, user string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/block", user)
	u.client.debug("block user")
	req, err := u.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := u.client.Do(ctx, req, nil)

	if err != nil {
		return resp, err
	}

	return resp, nil
}

// Unblock Unblock a user you previously blocked.
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersUnblock
func (u *UsersService) Unblock(ctx context.Context, user string) (*str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/block", user)
	u.client.debug("unblock user")
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.client.Do(ctx, req, nil)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetFollowers Returns all followers including when the relationship began.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFollowers
func (u *UsersService) GetFollowers(ctx context.Context, user string, options *uri.ListOptions) ([]*str.Follower, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/followers", userOrMe(user))
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.Follower{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetFollowing Returns all user's they follow including when the relationship began.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFollowing
func (u *UsersService) GetFollowing(ctx context.Context, user string, options *uri.ListOptions) ([]*str.Follower, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/following", userOrMe(user))
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.Follower{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetFollowedPeople Returns the actors, directors, writers and creators the authenticated user follows, newest first
// (VIP only). GetFollowing returns followed users.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFollowedPeopleAll
func (u *UsersService) GetFollowedPeople(ctx context.Context) ([]*str.FollowedPerson, *str.Response, error) {
	req, err := u.client.NewRequest(http.MethodGet, "users/me/following/people", nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.FollowedPerson{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFollowedPeopleTitles Returns movies and shows that are not out yet and have a person the authenticated user
// follows on them, soonest first, titles with no date last (VIP only).
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFollowedPeopleTitles
func (u *UsersService) GetFollowedPeopleTitles(ctx context.Context, opts *uri.ListOptions) ([]*str.FollowedPersonTitle, *str.Response, error) {
	url, err := uri.AddQuery("users/me/following/people/titles", opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.FollowedPersonTitle{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFriends Returns all friends for a user including when the relationship began.
// Friendship is a 2 way relationship where each user follows the other.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFriends
func (u *UsersService) GetFriends(ctx context.Context, user string, options *uri.ListOptions) ([]*str.Friend, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/friends", userOrMe(user))
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.Friend{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetHistory Returns movies and episodes that a user has watched, sorted by most recent.
// You can optionally limit the type to movies or episodes. The id (64-bit integer) in each
// history item uniquely identifies the event and can be used to remove individual events
// by using the /sync/history/remove method. The action will be set to scrobble, checkin,
// or watch.Specify a type and trakt item_id to limit the history for just that item.
// If the item_id is valid, but there is no history, an empty array will be returned.
// An id of 0 returns all entries instead of one history item.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersHistoryAll
func (u *UsersService) GetHistory(ctx context.Context, user string, strType string, id int, options *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	var url string

	if id > consts.ZeroValue {
		url = fmt.Sprintf("users/%s/history/%s/%d", userOrMe(user), strType, id)
	} else {
		url = fmt.Sprintf("users/%s/history/%s", userOrMe(user), strType)
	}

	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("url:" + url)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	items := []*str.ExportlistItem{}
	resp, err := u.client.Do(ctx, req, &items)

	if err != nil {
		return nil, resp, err
	}

	return items, resp, nil
}

// GetRatings Get a user's ratings filtered by type. You can optionally filter
// for a specific rating between 1 and 10. Send a comma separated string for
// rating if you need multiple ratings.
// An empty rating returns all ratings.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersRatingsTypedRating
func (u *UsersService) GetRatings(ctx context.Context, user string, strType string, rating string, options *uri.ListOptions) ([]*str.RatingListItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/ratings/%s", userOrMe(user), strType)
	if len(rating) > consts.ZeroValue {
		url = fmt.Sprintf("users/%s/ratings/%s/%s", userOrMe(user), strType, rating)
	}

	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch ratings url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.RatingListItem{}
	resp, err := u.client.Do(ctx, req, &list)

	if err != nil {
		u.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetWatchlist Returns all items in a user's watchlist filtered by type.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchlistTypedSorted
func (u *UsersService) GetWatchlist(ctx context.Context, user string, types string, sortBy string, sortHow string, options *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/watchlist/%s/%s/%s", userOrMe(user), types, sortBy, sortHow)
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch watchlist url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ExportlistItem{}
	resp, err := u.client.Do(ctx, req, &list)

	if err != nil {
		u.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetWatchlistComments Returns all top level comments for the watchlist.
// An empty sort leaves the segment out and Trakt sorts by newest; other sorts are oldest, likes and replies.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchlistComments
func (u *UsersService) GetWatchlistComments(ctx context.Context, user string, sort string, options *uri.ListOptions) ([]*str.ListComment, *str.Response, error) {
	var url string

	url = fmt.Sprintf("users/%s/watchlist/comments", userOrMe(user))
	if len(sort) > consts.ZeroValue {
		url = fmt.Sprintf("%s/%s", url, sort)
	}
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch watchlist comments url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ListComment{}
	resp, err := u.client.Do(ctx, req, &list)

	if err != nil {
		u.client.debug("fetch watchlist comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFavorites Returns the top 100 shows and movies a user has favorited.
// Apps should encourage user's to add favorites so the algorithm keeps getting better.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFavoritesTypedSorted
func (u *UsersService) GetFavorites(ctx context.Context, user string, strType string, sortBy string, sortHow string, options *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/favorites/%s/%s/%s", userOrMe(user), strType, sortBy, sortHow)

	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch favorites url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ExportlistItem{}
	resp, err := u.client.Do(ctx, req, &list)

	if err != nil {
		u.client.debug("fetch favorites err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetFavoritesComments Returns all top level comments for the favorites.
// An empty sort leaves the segment out and Trakt sorts by newest; other sorts are oldest, likes and replies.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFavoritesComments
func (u *UsersService) GetFavoritesComments(ctx context.Context, user string, sort string, options *uri.ListOptions) ([]*str.ListComment, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/favorites/comments", userOrMe(user))
	if len(sort) > consts.ZeroValue {
		url = fmt.Sprintf("%s/%s", url, sort)
	}
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch favorites comments url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ListComment{}
	resp, err := u.client.Do(ctx, req, &list)

	if err != nil {
		u.client.debug("fetch favorites comments err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetWatching Returns a movie or episode if the user is currently watching something.
// If they are not, it returns no data and a 204 HTTP status code.
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatching
func (u *UsersService) GetWatching(ctx context.Context, user string, options *uri.ListOptions) (*str.WatchingResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/watching", userOrMe(user))
	url, err := uri.AddQuery(url, options)
	if err != nil {
		return nil, nil, err
	}
	u.client.debug("fetch watching url:" + url)
	req, err := u.client.NewRequest("GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.WatchingResult)
	resp, err := u.client.Do(ctx, req, &result)

	if err != nil {
		u.client.debug("fetch watching err:" + err.Error())
		return nil, resp, err
	}

	return result, resp, nil
}

// Report Report a user for moderator review.
// Send a reason and optional message with additional context.
// A user can only have one pending report per reported user.
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersReport
func (u *UsersService) Report(ctx context.Context, user string, report *str.UserReport) (*str.UserReportResult, *str.Response, error) {
	var url string
	url = fmt.Sprintf("users/%s/report", user)
	u.client.debug("user report")
	req, err := u.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.UserReportResult)
	resp, err := u.client.Do(ctx, req, &result)
	if err != nil {
		return result, resp, err
	}

	return result, resp, nil
}

// GetSmartLists Returns all smart list definitions for a user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSmartListsPersonal
func (u *UsersService) GetSmartLists(ctx context.Context, user string) ([]*str.SmartList, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-lists", userOrMe(user))
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SmartList{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetSmartListDrafts Returns how many personal lists that stopped updating are ready to become smart lists, with the top three.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSmartListDraftsSummary
func (u *UsersService) GetSmartListDrafts(ctx context.Context, user string) (*str.SmartListDraftsSummary, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-list-drafts", userOrMe(user))
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartListDraftsSummary)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSmartListDraft Returns the ready-made smart list setup for a personal list that stopped updating.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersListsListSmartListDraft
func (u *UsersService) GetSmartListDraft(ctx context.Context, user string, listID string) (*str.SmartListDraft, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/lists/%s/smart-list-draft", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartListDraft)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// ConvertListToSmartList Turns a personal list that stopped updating into a smart list; the response holds the smart list ids.
// The API answers 201 when it converts the list and 200 when the list was converted before.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersListsListConvertToSmartList
func (u *UsersService) ConvertListToSmartList(ctx context.Context, user string, listID string, list *str.SmartListWrite) (*str.SmartList, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/lists/%s/smart-list-draft/convert", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPost, url, list)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartList)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetSmartList Returns a single smart list definition of a user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSmartListsSmartListSummary
func (u *UsersService) GetSmartList(ctx context.Context, user string, listID string) (*str.SmartList, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-lists/%s", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartList)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// AddSmartList Create a new smart list; the response holds its ids.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postUsersSmartListsCreate
func (u *UsersService) AddSmartList(ctx context.Context, user string, list *str.SmartListWrite) (*str.SmartList, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-lists", userOrMe(user))
	req, err := u.client.NewRequest(http.MethodPost, url, list)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartList)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// UpdateSmartList Update a smart list by sending 1 or more parameters; the slug is retained.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=putUsersSmartListsSmartListUpdate
func (u *UsersService) UpdateSmartList(ctx context.Context, user string, listID string, update *str.SmartListWrite) (*str.SmartList, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-lists/%s", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodPut, url, update)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.SmartList)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// DeleteSmartList Remove a smart list.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersSmartListsSmartListDelete
func (u *UsersService) DeleteSmartList(ctx context.Context, user string, listID string) (*str.Response, error) {
	var url = fmt.Sprintf("users/%s/smart-lists/%s", userOrMe(user), listID)
	req, err := u.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	return u.client.Do(ctx, req, nil)
}

// GetCommentReactions Returns comments the authenticated user has reacted to.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersReactionsComments
func (u *UsersService) GetCommentReactions(ctx context.Context, opts *uri.ListOptions) ([]*str.CommentReaction, *str.Response, error) {
	url, err := uri.AddQuery("users/reactions/comments", opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.CommentReaction{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetSocialActivity Returns recent activity of a user's friends, followers or following.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersActivities
func (u *UsersService) GetSocialActivity(ctx context.Context, user string, activityType string, opts *uri.SocialActivityOptions) ([]*str.SocialActivity, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/%s/activities", userOrMe(user), activityType)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SocialActivity{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetMonthInReview Returns a month-in-review summary for a user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersMonth_in_review
func (u *UsersService) GetMonthInReview(ctx context.Context, user string, year int, month int, opts *uri.ListOptions) (*str.Review, *str.Response, error) {
	return u.fetchReview(ctx, fmt.Sprintf("users/%s/mir/%d/%d", userOrMe(user), year, month), opts)
}

// GetYearInReview Returns a year-in-review summary for a user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersYear_in_review
func (u *UsersService) GetYearInReview(ctx context.Context, user string, year int, opts *uri.ListOptions) (*str.Review, *str.Response, error) {
	return u.fetchReview(ctx, fmt.Sprintf("users/%s/yir/%d", userOrMe(user), year), opts)
}

// GetYearInReviewPersona Returns the watching persona a user earned for a year in review (VIP only, 2026 or later).
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersYear_in_review_persona
func (u *UsersService) GetYearInReviewPersona(ctx context.Context, user string, year int) (*str.ReviewPersona, *str.Response, error) {
	var url = fmt.Sprintf("users/%s/yir/%d/persona", userOrMe(user), year)
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.ReviewPersona)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

func (u *UsersService) fetchReview(ctx context.Context, url string, opts *uri.ListOptions) (*str.Review, *str.Response, error) {
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.Review)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetWatchlistBySort Returns watchlist items of one type sorted by the {sort} path value; routeType is movies, shows or movie,show.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchlistMovies
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchlistShows
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersWatchlistAll
func (u *UsersService) GetWatchlistBySort(ctx context.Context, user string, routeType string, sort string, opts *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	return u.fetchSortedItems(ctx, fmt.Sprintf("users/%s/watchlist/%s/%s", userOrMe(user), routeType, sort), opts)
}

// GetFavoritesBySort Returns favorites of one type sorted by the {sort} path value; routeType is movies, shows or media.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFavoritesMedia
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFavoritesMovies
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersFavoritesShows
func (u *UsersService) GetFavoritesBySort(ctx context.Context, user string, routeType string, sort string, opts *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	return u.fetchSortedItems(ctx, fmt.Sprintf("users/%s/favorites/%s/%s", userOrMe(user), routeType, sort), opts)
}

func (u *UsersService) fetchSortedItems(ctx context.Context, url string, opts *uri.ListOptions) ([]*str.ExportlistItem, *str.Response, error) {
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.ExportlistItem{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// UpdateSettings Update settings of the authenticated user; Trakt answers 201 without a body.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=putUsersSaveSettings
func (u *UsersService) UpdateSettings(ctx context.Context, settings *str.SettingsUpdate) (*str.Response, error) {
	req, err := u.client.NewRequest(http.MethodPut, "users/settings", settings)
	if err != nil {
		return nil, err
	}

	return u.client.Do(ctx, req, nil)
}

// AddSavedFilters Create saved filters for the authenticated user.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API answers 410 saved_filters_retired (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) AddSavedFilters(_ context.Context, _ []*str.SavedFilterAdd) (*str.SavedFiltersResult, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodPost, "users/saved_filters")
}

// DeleteSavedFilter Delete a saved filter by id.
//
// Deprecated: Trakt dropped this endpoint from its API contract on 2026-10-13; the live API answers 410 saved_filters_retired (checked 2026-11-20).
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) DeleteSavedFilter(_ context.Context, _ int) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodDelete, "users/saved_filters/{id}")
}

// GetDataSyncs Returns the authenticated user's data syncs; a non-empty syncType (younify, plex, import) filters them.
// An empty syncType returns syncs of all types.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSyncsList
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSyncsListByType
func (u *UsersService) GetDataSyncs(ctx context.Context, syncType string, opts *uri.ListOptions) ([]*str.DataSync, *str.Response, error) {
	var url = "users/syncs"
	if len(syncType) > consts.ZeroValue {
		url = fmt.Sprintf("users/syncs/%s", syncType)
	}
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.DataSync{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetDataSync Returns a single data sync of the authenticated user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSyncsDetails
func (u *UsersService) GetDataSync(ctx context.Context, id int) (*str.DataSync, *str.Response, error) {
	req, err := u.client.NewRequest(http.MethodGet, fmt.Sprintf("users/syncs/%d", id), nil)
	if err != nil {
		return nil, nil, err
	}

	result := new(str.DataSync)
	resp, err := u.client.Do(ctx, req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetDataSyncItems Returns the paused or skipped items of a data sync; section is paused or skipped.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSyncsPaused
// API docs: https://developer.trakt.tv/?section=reference&operation=getUsersSyncsSkipped
func (u *UsersService) GetDataSyncItems(ctx context.Context, id int, section string, opts *uri.ListOptions) ([]*str.SyncItem, *str.Response, error) {
	url, err := uri.AddQuery(fmt.Sprintf("users/syncs/%d/%s", id, section), opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := u.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.SyncItem{}
	resp, err := u.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// UndoDataSync Undoes a data sync: reverses every item it imported.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteUsersSyncsUndo
func (u *UsersService) UndoDataSync(ctx context.Context, id int) (*str.Response, error) {
	req, err := u.client.NewRequest(http.MethodDelete, fmt.Sprintf("users/syncs/%d", id), nil)
	if err != nil {
		return nil, err
	}

	return u.client.Do(ctx, req, nil)
}

// GetPlexSettings Returns the Plex connection, webhook, sync selection and toggles of the authenticated user.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-27; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) GetPlexSettings(_ context.Context) (*str.PlexSettings, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "users/settings/plex")
}

// UpdatePlexSettings Writes Plex toggles, selection and home users; omitted keys are left unchanged (204).
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-27; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) UpdatePlexSettings(_ context.Context, _ *str.PlexSettingsUpdate) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPut, "users/settings/plex")
}

// ConnectPlex Mints a Plex web auth URL that returns to returnURL.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-18; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) ConnectPlex(_ context.Context, _ *str.PlexConnect) (*str.PlexConnectResult, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodPost, "users/settings/plex/connect")
}

// DisconnectPlex Destroys the Plex authorization and clears the selection and sync state (204).
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-27; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) DisconnectPlex(_ context.Context) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodDelete, "users/settings/plex/connect")
}

// GetPlexServers Lists the user's Plex servers.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-18; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) GetPlexServers(_ context.Context) (*str.PlexServers, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "users/settings/plex/servers")
}

// GetPlexServerAccounts Returns the home accounts and syncable libraries of a Plex server.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-18; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) GetPlexServerAccounts(_ context.Context, _ string) (*str.PlexServerAccounts, *str.Response, error) {
	return nil, nil, removedEndpoint(http.MethodGet, "users/settings/plex/servers/{server_id}")
}

// SyncPlex Enqueues a Plex sync now (201); 422 when there is no server to sync.
//
// Deprecated: Trakt removed this endpoint from its API contract on 2026-11-18; the live API no longer serves it.
// Its code is removed: the method sends no request and returns an *EndpointRemovedError.
func (*UsersService) SyncPlex(_ context.Context, _ *str.PlexSyncRequest) (*str.Response, error) {
	return nil, removedEndpoint(http.MethodPost, "users/settings/plex/sync")
}
