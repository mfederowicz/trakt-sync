package trakt

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/mfederowicz/trakt-sync/consts"
	"github.com/mfederowicz/trakt-sync/str"
	"github.com/mfederowicz/trakt-sync/uri"
)

// ListsService  handles communication with the lists related
// methods of the Trakt API.
type ListsService Service

// GetTrendingLists Returns all lists with the most likes and comments over the last 7 days.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsTrending
func (l *ListsService) GetTrendingLists(ctx context.Context, opts *uri.ListOptions) ([]*str.List, *str.Response, error) {
	var url string

	url = "lists/trending"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	l.client.debug("fetch trending url:" + url)
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.List{}
	resp, err := l.client.Do(ctx, req, &list)

	if err != nil {
		l.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetPopularLists Returns the most popular lists. Popularity is calculated using total number of likes and comments..
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsPopular
func (l *ListsService) GetPopularLists(ctx context.Context, opts *uri.ListOptions) ([]*str.List, *str.Response, error) {
	var url string

	url = "lists/popular"
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	l.client.debug("fetch trending url:" + url)
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.List{}
	resp, err := l.client.Do(ctx, req, &list)

	if err != nil {
		l.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// GetList Returns a single list. Use the /lists/:id/items method to get the actual items this list contains.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsSummary
func (l *ListsService) GetList(ctx context.Context, id string, opts *uri.ListOptions) (*str.PersonalList, *str.Response, error) {
	var url = fmt.Sprintf("lists/%s", id)
	l.client.debug("fetch single list:" + url)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := new(str.PersonalList)
	resp, err := l.client.Do(ctx, req, &list)

	if resp != nil && resp.StatusCode == http.StatusNotFound {
		err = fmt.Errorf("list not found with traktId:%s", id)
	}

	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}

// GetAllUsersWhoLikedList Returns all users who liked a list.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsLikes
func (l *ListsService) GetAllUsersWhoLikedList(ctx context.Context, opts *uri.ListOptions, id string) ([]*str.UserLike, *str.Response, error) {
	var url = fmt.Sprintf("lists/%s/likes", id)
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}
	l.client.debug("fetch likes url:" + url)
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.UserLike{}
	resp, err := l.client.Do(ctx, req, &list)

	if err != nil {
		l.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return list, resp, nil
}

// LikeList Votes help determine popular lists. Only one like is allowed per list per user.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postListsLike
func (l *ListsService) LikeList(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("lists/%s/like", id)
	l.client.debug("send like for single list:" + url)
	req, err := l.client.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := l.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// RemoveLikeList Remove a like on a list.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=deleteListsUnlike
func (l *ListsService) RemoveLikeList(ctx context.Context, id string) (*str.Response, error) {
	var url = fmt.Sprintf("lists/%s/like", id)
	l.client.debug("remove like for single list:" + url)
	req, err := l.client.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := l.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetListItems Returns items from single list. An empty t returns items of all types.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsItemsAll
func (l *ListsService) GetListItems(ctx context.Context, id string, t string, opts *uri.ListOptions) ([]*str.UserListItem, *str.Response, error) {
	var url string

	if t != consts.EmptyString {
		url = fmt.Sprintf("lists/%s/items/%s", id, t)
	} else {
		url = fmt.Sprintf("lists/%s/items", id)
	}
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	l.client.debug("list url:" + url)
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	lists := []*str.UserListItem{}
	resp, err := l.client.Do(ctx, req, &lists)

	if err != nil {
		l.client.debug("fetch lists err:" + err.Error())
		return nil, resp, err
	}

	return lists, resp, nil
}

// GetListComments Returns comments from single list. An empty sort uses the API default.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsComments
func (l *ListsService) GetListComments(ctx context.Context, id string, sort string, opts *uri.ListOptions) ([]*str.ListComment, *str.Response, error) {
	var url string

	if sort != consts.EmptyString {
		url = fmt.Sprintf("lists/%s/comments/%s", id, sort)
	} else {
		url = fmt.Sprintf("lists/%s/comments", id)
	}
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	l.client.debug("list url:" + url)
	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	lists := []*str.ListComment{}
	resp, err := l.client.Do(ctx, req, &lists)

	if err != nil {
		// if it's just a 404, don't return that as an error
		_, err = parseBoolResponse(err)
		return nil, resp, err
	}

	return lists, resp, nil
}

// GetTrendingListsByType Returns trending lists of the given type, ordered by current activity.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsTrendingByType
func (l *ListsService) GetTrendingListsByType(ctx context.Context, listType string, opts *uri.ListOptions) ([]*str.List, *str.Response, error) {
	return l.fetchLists(ctx, fmt.Sprintf("lists/trending/%s", listType), opts)
}

// GetPopularListsByType Returns popular lists of the given type, ordered by long-term activity.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=getListsPopularByType
func (l *ListsService) GetPopularListsByType(ctx context.Context, listType string, opts *uri.ListOptions) ([]*str.List, *str.Response, error) {
	return l.fetchLists(ctx, fmt.Sprintf("lists/popular/%s", listType), opts)
}

// ReportList Report a list for moderator review.
//
// API docs: https://developer.trakt.tv/?section=reference&operation=postListsReport
func (l *ListsService) ReportList(ctx context.Context, id string, report *str.ListReport) (*str.Response, error) {
	var url = fmt.Sprintf("lists/%s/report", id)
	req, err := l.client.NewRequest(http.MethodPost, url, report)
	if err != nil {
		return nil, err
	}

	resp, err := l.client.Do(ctx, req, nil)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		return resp, fmt.Errorf(consts.ListReportPending, id)
	}
	if err != nil {
		return resp, err
	}

	return resp, nil
}

func (l *ListsService) fetchLists(ctx context.Context, url string, opts *uri.ListOptions) ([]*str.List, *str.Response, error) {
	url, err := uri.AddQuery(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := l.client.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	list := []*str.List{}
	resp, err := l.client.Do(ctx, req, &list)
	if err != nil {
		return nil, resp, err
	}

	return list, resp, nil
}
