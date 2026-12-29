#### Users:
##### Fetch settings for current user:
```console
$ ./trakt-sync users -a settings
```
##### Update settings - via -items flag or stdin:
Send only the values to change: a `user` block (`name`, `about`, `location`, `private`, `dob`) and/or a `browsing` block
(`genres`, `spoilers` with `show`/`hide`, `watchnow`, `dark_knight` `true`/`false`/`auto`, `watch_only_once`, `show_rating_prompt`, `locale`).
```console
$ echo '{"browsing":{"spoilers":{"episodes":"hide"}}}' | ./trakt-sync users -a update_settings
```
##### Following requests:
```console
$ ./trakt-sync users -a following_requests
```
##### Follower requests:
```console
$ ./trakt-sync users -a follower_requests
```
##### Approve Follower requests (with request id):
```console
$ ./trakt-sync users -a follower_requests -follower_request 123
```
##### Deny Follower requests (with request id):
```console
$ ./trakt-sync users -a follower_requests -follower_request 123 -deny
```
##### Fetch saved filters (removed)
Trakt removed this route from its API on 2026-12-11 ([trakt/trakt-api#1111](https://github.com/trakt/trakt-api/issues/1111));
the live API already answered `410 {"error":"saved_filters_retired"}` for every section since 2026-12-07. The code
behind the action is removed: it sends no request and stops with a notice:
```console
$ ./trakt-sync users -a saved_filters -t movies
users -a saved_filters is removed since 2026-12-25: Trakt retired saved filters, the live API answers 410 saved_filters_retired; no request was sent
```
##### Add and delete saved filters (removed)
Trakt dropped both endpoints from its API contract on 2026-10-13, and since 2026-11-20 the live API answers
`410 {"error":"saved_filters_retired"}`. The code behind `add_saved_filters` and `delete_saved_filter` is removed: they
send no request and stop with a notice:
```console
$ ./trakt-sync users -a delete_saved_filter -i 101
users -a delete_saved_filter is removed since 2026-12-07: Trakt retired saved filters, the live API answers 410 saved_filters_retired; no request was sent
```
##### Export hidden items for a section (movie,show,season,user):
Sections: `calendar` (default), `progress_watched`, `progress_collected`, `recommendations`, `comments`, `dropped`.
The same sections are checked for `add_hidden_items` and `remove_hidden_items`.
```console
$ ./trakt-sync users -a hidden_items -t show -section calendar
```
```console
$ ./trakt-sync users -a hidden_items -t show -section progress_watched
```
```console
$ ./trakt-sync users -a hidden_items -t show -section progress_collected
```
```console
$ ./trakt-sync users -a hidden_items -t show -section recommendations
```
```console
$ ./trakt-sync users -a hidden_items -t user -section comments
```
Each hidden user is exported with `"type": "user"` and a `user` object. Until at least 2026-10-02 the live API answered the `comments` section with `[]` even when a user was hidden; since 2026-11-14 it lists them.
```console
$ ./trakt-sync users -a hidden_items -t show -section dropped
```

##### Add hidden items - via -items flag
```console
$ ./trakt-sync users -a add_hidden_items -items export_users_all.json
```
```console
$ ./trakt-sync users -a add_hidden_items -t movie -items export_users_all.json
```
```console
$ ./trakt-sync users -a add_hidden_items -t show -items export_users_all.json
```
```console
$ ./trakt-sync users -a add_hidden_items -t season -items export_users_all.json
```
```console
$ ./trakt-sync users -a add_hidden_items -t user -items export_users_all.json
```
##### Add hidden items - via stdin
```console
$ cat export_users_all.json | ./trakt-sync users -a add_hidden_items
```
```console
$ cat export_users_all.json | ./trakt-sync users -a add_hidden_items -t movie
```
```console
$ cat export_users_all.json | ./trakt-sync users -a add_hidden_items -t show
```
```console
$ cat export_users_all.json | ./trakt-sync users -a add_hidden_items -t season
```
```console
$ cat export_users_all.json | ./trakt-sync users -a add_hidden_items -t user
```
##### Remove hidden items - via -items flag
```console
$ ./trakt-sync users -a remove_hidden_items -items export_users_all.json
```
```console
$ ./trakt-sync users -a remove_hidden_items -t movie -items export_users_all.json
```
```console
$ ./trakt-sync users -a remove_hidden_items -t show -items export_users_all.json
```
```console
$ ./trakt-sync users -a remove_hidden_items -t season -items export_users_all.json
```
```console
$ ./trakt-sync users -a remove_hidden_items -section progress_watched -items export_users_all.json
```
```console
$ ./trakt-sync users -a remove_hidden_items -t user -items export_users_all.json
```
##### Remove hidden items - via stdin
```console
$ cat export_users_all.json | ./trakt-sync users -a remove_hidden_items
```
```console
$ cat export_users_all.json | ./trakt-sync users -a remove_hidden_items -t movie
```
```console
$ cat export_users_all.json | ./trakt-sync users -a remove_hidden_items -t show
```
```console
$ cat export_users_all.json | ./trakt-sync users -a remove_hidden_items -t season
```
```console
$ cat export_users_all.json | ./trakt-sync users -a remove_hidden_items -t user
```
##### Fetch user profile:
```console
$ ./trakt-sync users -a profile -u username
```
##### Fetch user likes:
```console
$ ./trakt-sync users -a likes -u username
```
```console
$ ./trakt-sync users -a likes -u username -ex comments
```
##### Fetch user collection:
```console
$ ./trakt-sync users -a collection -u username
```
```console
$ ./trakt-sync users -a collection -u username -ex comments
```
```console
$ ./trakt-sync users -a collection -u username -t movies
```
```console
$ ./trakt-sync users -a collection -u username -t shows
```
##### Fetch user comments:
```console
$ ./trakt-sync users -a comments
```
```console
$ ./trakt-sync users -a comments -comment_type all
```
```console
$ ./trakt-sync users -a comments -comment_type reviews
```
```console
$ ./trakt-sync users -a comments -comment_type shouts
```
```console
$ ./trakt-sync users -a comments -t all -include_replies true
```
```console
$ ./trakt-sync users -a comments -t movies -include_replies true
```
```console
$ ./trakt-sync users -a comments -t shows -include_replies true
```
```console
$ ./trakt-sync users -a comments -t seasons -include_replies true
```
```console
$ ./trakt-sync users -a comments -t episodes -include_replies true
```
```console
$ ./trakt-sync users -a comments -t lists -comment_type reviews  -include_replies true
```
```console
$ ./trakt-sync users -a comments -t lists -comment_type reviews  -include_replies false
```
```console
$ ./trakt-sync users -a comments -t lists -comment_type reviews  -include_replies only
```
##### Fetch user notes:
```console
$ ./trakt-sync users -a notes
```
```console
$ ./trakt-sync users -a notes -t all
```
```console
$ ./trakt-sync users -a notes -t movies
```
```console
$ ./trakt-sync users -a notes -t shows
```
```console
$ ./trakt-sync users -a notes -t seasons
```
```console
$ ./trakt-sync users -a notes -t episodes
```
```console
$ ./trakt-sync users -a notes -t people
```
```console
$ ./trakt-sync users -a notes -t history
```
```console
$ ./trakt-sync users -a notes -t collection
```
```console
$ ./trakt-sync users -a notes -t ratings
```
##### Export movies or shows or episodes from user lists:
```console
$ ./trakt-sync users -a lists -u username -i 123456 -t episodes
```
```console
$ ./trakt-sync users -a lists -u username -i 123456 -t shows
```
```console
$ ./trakt-sync users -a lists -u username -i 123456 -t movies
```
The API contract names the list item types in the singular, and several can be combined: `movie`, `show`, `movie,show`,
`movie,show,season,episode`.
```console
$ ./trakt-sync users -a lists -u username -i 123456 -t movie,show
```
##### Fetch lists for selected user:
```console
$ ./trakt-sync users -a lists -u username -> export_users_lists.json
```
Without `-i` the lists overview is the result: it prints the id of every list and how to export the items of one (`-i <list id>`).
Paging of the overview follows `per_page` and `pages_limit` from the config file; with `-i` the list must be on one of the fetched pages.
`-ex images` adds the list posters:
```console
$ ./trakt-sync users -a lists -u username -ex images
```
`-sort_how asc|desc` sets the direction of the lists overview. `-sort_by` is sent too, as the Trakt API contract lists it for this route,
but on 2026-10-04 the live API kept the same order (rank) for every value tried and only applied the direction.
```console
$ ./trakt-sync users -a lists -u username -sort_how desc
```
##### Create personal list for selected user - via -items flag:
```console
$ ./trakt-sync users -a add_list -items personal_list.json
```
##### Create personal list for selected user - via stdin:
```console
$ cat personal_list.json | ./trakt-sync users -a add_list
```
##### Reorder lists - via -items flag:
```console
$ ./trakt-sync users -a reorder_lists -items personal_lists.json
```
##### Reorder lists - via stdin
```console
$ cat personal_lists.json | ./trakt-sync users -a reorder_lists
```
##### Fetch lists  a user can collaborate on:
```console
$ ./trakt-sync users -a collaborations -u username
```
##### Fetch single personal list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a list -u username -i 123456
```
##### Update single personal list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a update_list -u username -i 123456 -description "short watchlist description" -sort_how asc
```
```console
$ ./trakt-sync users -a update_list -u username -i 123456 -description "short watchlist description" -sort_by added
```
```console
$ ./trakt-sync users -a update_list -u username -i 123456 -sort_by added -sort_how desc
```
`update_list` changes only what you give: `-description`, `-privacy`, `-allow_comments`, `-display_numbers`, `-sort_by` and `-sort_how`. A setting without its flag keeps the value the list has.
`-display_numbers` and `-allow_comments` turn a setting on; write `=false` to turn it off:
```console
$ ./trakt-sync users -a update_list -u username -i 123456 -display_numbers=false -allow_comments
```
##### Delete single personal list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a delete_list -u username -i 123456
```
##### Fetch smart lists for selected user:
Smart lists are saved filters on a source (`trending`, `popular`, `anticipated`, `recommendations`, `discover`, `watchlist`, `library`);
`smart_lists -a items -i <slug>` returns what a list resolves to.
```console
$ ./trakt-sync users -a smart_lists -> export_users_smart_lists.json
```
##### Fetch single smart list (slug):
```console
$ ./trakt-sync users -a smart_list -i <slug> -> export_users_smart_list_<slug>.json
```
##### Create smart list - via -items flag or stdin:
`name`, `source` and `media_type` (`movies`, `shows`, `media`) are required; `filters` and `privacy` (`public`, `private`, `friends`) are optional.
Smart lists are VIP Enhanced: a non-VIP account has a limit on how many it can create.
`filters` also takes `studios` and `people` (lists; a value that starts with `-` is left out), `people_operator` (`and`, `or`), `people_role` (`any`, `cast`, `directing`, `writing`, `producing`),
`released_within_days` (1 to 3650) and the ranges `tmdb_ratings`, `metascores`, `votes` and `imdb_votes` (`[min, max]`).
`awards` (award slugs, like `oscars-best-picture`), `award_years` (ceremony years `[min, max]`) and `award_won` (`true` keeps only the winners) filter by award nominations and wins.
```json
{
  "name": "Popular sci-fi",
  "source": "popular",
  "media_type": "movies",
  "filters": {"genres": ["science-fiction"], "years": [2015, 2026], "ratings": [70, 100], "ignore_watched": true},
  "privacy": "private"
}
```
```console
$ ./trakt-sync users -a add_smart_list -items smart_list.json -> users_add_smart_list_results.json
```
```console
$ cat smart_list.json | ./trakt-sync users -a add_smart_list
```
##### Update smart list (slug) - via -items flag or stdin:
Send only the fields to change; the slug stays the same.
```console
$ echo '{"privacy":"public"}' | ./trakt-sync users -a update_smart_list -i <slug> -> export_users_update_smart_list_results.json
```
##### Delete smart list (slug):
```console
$ ./trakt-sync users -a delete_smart_list -i <slug>
```
##### Fetch the lists that are ready to become smart lists:
A personal list that stopped updating (its `stale_origin` is set) can have a ready-made smart list setup, a "draft". The summary gives the number of such lists, the best `confidence` and the top three lists. Only the owner can read it.
```console
$ ./trakt-sync users -a smart_list_drafts -> export_users_smart_list_drafts.json
```
##### Fetch the smart list draft of a personal list (Trakt ID or Trakt slug):
`filters`, `source` and `media_type` of the draft have the shape `add_smart_list` takes; `confidence` (0 to 1) is the share of the list's current titles the setup brings back. A list without a good setup ends with `no smart list draft for list`.
```console
$ ./trakt-sync users -a smart_list_draft -i <list> -> export_users_smart_list_draft_<list>.json
```
##### Turn a personal list into a smart list - via -items flag or stdin:
Takes the same JSON as `add_smart_list` (`name`, `source`, `media_type`, optional `filters` and `privacy`), usually built from the draft. The list keeps its address and its items are then served from the smart list. Running it again on a converted list returns the existing smart list.
```console
$ ./trakt-sync users -a convert_to_smart_list -i <list> -items smart_list.json -> users_convert_to_smart_list_results.json
```
##### Fetch all users who liked a list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a list_likes -u username -i 123456
```
##### Like a list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a list_like -u username -i 123456
```
##### Remove like on a list (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a list_like -u username -i 123456 -delete
```
##### Get single personal list items (Trakt ID or Trakt slug):
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_how asc
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_how des
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by rank
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by added
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by title
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by released
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by runtime
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by popularity
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by random
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -sort_by percentage
```

```console
🔥VIP Only including imdb_rating, tmdb_rating, rt_tomatometer, rt_audience, metascore, votes,
imdb_votes, and tmdb_votes. If sent for a non VIP, the items will fall back to rank.
```

##### Add items to personal list - via -items flag
```console
$ ./trakt-sync users -u username -i 123456 -t movies -a add_list_items -items export_users_list_movies.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t shows -a add_list_items -items export_users_list_shows.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t episodes -a add_list_items -items export_users_list_episodes.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t seasons -a add_list_items -items export_users_list_seasons.json
```
##### Add items to personal list - via stdin
```console
$ cat export_users_list_movies.json | ./trakt-sync users -u username -i 123456 -t movies -a add_list_items
```
```console
$ cat export_users_list_shows.json | ./trakt-sync users -u username -i 123456 -t shows -a add_list_items
```
```console
$ cat export_users_list_episodes.json | ./trakt-sync users -u username -i 123456 -t episodes -a add_list_items
```
```console
$ cat export_users_list_seasons.json | ./trakt-sync users -u username -i 123456 -t seasons -a add_list_items
```
```console
$ cat export_users_list_all.json | ./trakt-sync users -u username -i 123456 -t seasons -a add_list_items
```
The `notes` of each item in the input are sent with it. Trakt saves them only when the list owner is a VIP.
##### Remove items from personal list - via -items flag
```console
$ ./trakt-sync users -u username -i 123456 -t movies -a remove_list_items -items export_users_list_movies.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t shows -a remove_list_items -items export_users_list_shows.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t episodes -a remove_list_items -items export_users_list_episodes.json
```
```console
$ ./trakt-sync users -u username -i 123456 -t seasons -a remove_list_items -items export_users_list_seasons.json
```
##### Remove items from personal list - via stdin
```console
$ cat export_users_list_movies.json | ./trakt-sync users -u username -i 123456 -t movies -a remove_list_items
```
```console
$ cat export_users_list_shows.json | ./trakt-sync users -u username -i 123456 -t shows -a remove_list_items
```
```console
$ cat export_users_list_episodes.json | ./trakt-sync users -u username -i 123456 -t episodes -a remove_list_items
```
```console
$ cat export_users_list_seasons.json | ./trakt-sync users -u username -i 123456 -t seasons -a remove_list_items
```
```console
$ cat export_users_list_all.json | ./trakt-sync users -u username -i 123456 -t seasons -a remove_list_items
```
##### Reorder items from personal list - via -items flag
```console
$ ./trakt-sync users -a reorder_list_items -items export_users_list_movies.json
```
##### Reorder items from personal list - via stdin
```console
$ cat export_users_list_movies.json | ./trakt-sync users -a reorder_list_items
```
##### Update list item (notes):
```console
$ ./trakt-sync users -a update_list_item -u username -i 27316587 -list_item_id 996953153 -notes "best romcom"
```
##### Get all list comments
Without `-s` no sort is sent and Trakt sorts by `newest`; `-s` is `newest`, `oldest`, `likes` or `replies`.
```console
$ ./trakt-sync users -a list_comments -i star-wars-in-machete-order -s likes
```
```console
$ ./trakt-sync users -a list_comments -i star-wars-in-machete-order -s replies
```
```console
$ ./trakt-sync users -a list_comments -i star-wars-in-machete-order -s newest
```
```console
$ ./trakt-sync users -a list_comments -i star-wars-in-machete-order -s oldest
```
##### List report
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r duplicate -message "Duplicate of another list"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r remove -message "Should be removed from Trakt"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r metadata -message "Metadata is wrong (name, description, etc)"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r adult -message "Contains adult content"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r language -message "Not in English"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r spam -message "Spam or self-promotion"
```
```console
$ ./trakt-sync users -a list_report -u username -i star-wars-in-machete-order -r other -message "Anything else"
```
##### Follow user:
```console
$ ./trakt-sync users -a follow -u username
```
##### Unfollow user:
```console
$ ./trakt-sync users -a unfollow -u username
```
##### Get blocked users
```console
$ ./trakt-sync users -a blocked_users
```
##### Block user
```console
$ ./trakt-sync users -a block -u username
```
##### Unblock user
```console
$ ./trakt-sync users -a unblock -u username
```
##### Get followers
```console
$ ./trakt-sync users -a followers -u username
```
##### Get following
```console
$ ./trakt-sync users -a following -u username
```
##### Get followed people (VIP only)
The actors, directors, writers and creators you follow, newest first (`people -a follow` follows one). Always your own account, `-u` is ignored.
Without Trakt VIP the action stops with an error:
```console
$ ./trakt-sync users -a following_people
```
##### Get upcoming titles from followed people (VIP only)
Movies and shows that are not out yet and have someone you follow on them, soonest first, titles with no date last. `people` holds everyone
you follow on that title with their `roles` (`acting`, `directing`, `writing`, `creating`). Always your own account, `-u` is ignored.
All pages are fetched (paging follows `per_page` and `pages_limit`):
```console
$ ./trakt-sync users -a following_people_titles
```
##### Get friends
```console
$ ./trakt-sync users -a friends -u username
```
##### Get history last 7 days
```console
$ ./trakt-sync users -a history -u username -start_at 2025-06-01 -end_at 2025-06-07
```
##### Get history filter by type
```console
$ ./trakt-sync users -a history -u username -t movies
```
```console
$ ./trakt-sync users -a history -u username -t shows
```
```console
$ ./trakt-sync users -a history -u username -t seasons
```
```console
$ ./trakt-sync users -a history -u username -t episodes
```
##### Get history filter for specific item
```console
$ ./trakt-sync users -a history -u username -t movies -item_id 123456
```
##### Get user ratings - movies - all ratings
```console
$ ./trakt-sync users -a ratings -t movies
```
##### Get user ratings - shows - filter for specific rating from 1 to 10
```console
$ ./trakt-sync users -a ratings -t shows -rating 1,2,3
```
##### Get user ratings - seasons
```console
$ ./trakt-sync users -a ratings -t seasons
```
##### Get user ratings - episodes
```console
$ ./trakt-sync users -a ratings -t episodes
```
##### Get user ratings - all ratings
```console
$ ./trakt-sync users -a ratings -t all
```
##### Get user watchlist
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_how asc
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_how des
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by rank
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by added
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by title
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by released
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by runtime
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by popularity
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by random
```
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort_by percentage
```

```console
🔥VIP Only sort_by including imdb_rating, tmdb_rating, rt_tomatometer, rt_audience, metascore, votes,
imdb_votes, and tmdb_votes. If sent for a non VIP, the items will fall back to rank.
```
`-sort` uses the `/{type}/{sort}` route instead (`rank`, `added`, `title`, `released`, `runtime`, `popularity`, `percentage`,
`votes`; with `-t all`, `movies` or `shows`):
```console
$ ./trakt-sync users -a watchlist -u username -t movies -sort added
```
🔥VIP Only `-sort for_you` and `-sort cleanup` work on the watchlist only (not on `favorites`). With `cleanup` every item carries
up to 2 `cleanup_reasons` (`age`, `rating`, `ended`, `runtime` or `taste`), kept in the export:
```console
$ ./trakt-sync users -a watchlist -u username -t all -sort cleanup
```
`-ignore_watched true` leaves out what you already watched; it also takes `ignore_watched` from the config file. `-ignore_collected` and
`-ignore_watchlisted` are not sent: on 2026-11-15 the live API ignored both on the watchlist.
```console
$ ./trakt-sync users -a watchlist -t movies -ignore_watched true
```
##### Get user watchlist comments
Without `-s` no sort is sent and Trakt sorts by `newest`; `-s` is `newest`, `oldest`, `likes` or `replies`.
```console
$ ./trakt-sync users -a watchlist_comments -u username -s likes
```
```console
$ ./trakt-sync users -a watchlist_comments -u username -s replies
```
```console
$ ./trakt-sync users -a watchlist_comments -u username -s newest
```
```console
$ ./trakt-sync users -a watchlist_comments -u username -s oldest
```
##### Get user favorites
```console
$ ./trakt-sync users -a favorites -t movies -sort_how asc
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_how des
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by rank
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by added
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by title
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by released
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by runtime
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by popularity
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by random
```
```console
$ ./trakt-sync users -a favorites -t movies -sort_by percentage
```
```console

🔥VIP Only sort_by including imdb_rating, tmdb_rating, rt_tomatometer, rt_audience, metascore, votes,
imdb_votes, and tmdb_votes. If sent for a non VIP, the items will fall back to rank.
```
`-sort` uses the `/{type}/{sort}` route instead (same values as for the watchlist; `-t all` asks for `media`):
```console
$ ./trakt-sync users -a favorites -sort released
```
##### Get user favorites comments
Without `-s` no sort is sent and Trakt sorts by `newest`; `-s` is `newest`, `oldest`, `likes` or `replies`.
```console
$ ./trakt-sync users -a favorites_comments -u username -s likes
```
```console
$ ./trakt-sync users -a favorites_comments -u username -s replies
```
```console
$ ./trakt-sync users -a favorites_comments -u username -s newest
```
```console
$ ./trakt-sync users -a favorites_comments -u username -s oldest
```
##### Get user watching
```console
$ ./trakt-sync users -a watching -u username
```
##### Fetch watched movies for selected user:
`-t` is `movies` or `shows`; without `-t`, `watched` uses `movies`.
```console
$ ./trakt-sync users -a watched -t movies -u sean
```
##### Fetch watched shows for selected user:
```console
$ ./trakt-sync users -a watched -t shows -u sean
```
##### Fetch watched shows for selected user without seasons:
```console
$ ./trakt-sync users -a watched -t shows -u sean --ex noseasons
```
##### Fetch stats for selected user:
Trakt computes stats for VIP users only (🔥 VIP Only, since 2026-09: [trakt/trakt-api#929](https://github.com/trakt/trakt-api/issues/929)). For a non-VIP account Trakt answers with every count at `0`, even when the account has plays: these zeros are placeholders, not real data, and Trakt says this response will change ([trakt/trakt-api#1099](https://github.com/trakt/trakt-api/issues/1099)). Check the `vip` field from `users -a profile -u <user>` before you trust the export. If Trakt answers `204 No Content`, the action prints `users -a stats: Trakt has no stats for <user> (stats are computed for VIP users only), nothing was written` and writes no file.
```console
$ ./trakt-sync users -a stats -u sean
```
##### Report user:
```console
$ ./trakt-sync users -a report -u username -r duplicate -message "Duplicate of another list"
```
```console
$ ./trakt-sync users -a report -u username -r remove -message "Should be removed from Trakt"
```
```console
$ ./trakt-sync users -a report -u username -r metadata -message "Metadata is wrong (name, description, etc)"
```
```console
$ ./trakt-sync users -a report -u username -r adult -message "Contains adult content"
```
```console
$ ./trakt-sync users -a report -u username -r language -message "Not in English"
```
```console
$ ./trakt-sync users -a report -u username -r spam -message "Spam or self-promotion"
```
```console
$ ./trakt-sync users -a report -u username -r other -message "Anything else"
```
##### Get comments you reacted to
```console
$ ./trakt-sync users -a comment_reactions -> export_users_comment_reactions.json
```
```console
$ ./trakt-sync users -a comment_reactions -ex min
```
##### Get social activity (friends, followers or following)
> **Note:** as of 2026-09-25 Trakt answers `activities`, `month_in_review` and `year_in_review` with 401 for API apps (other OAuth
> routes work with the same token); they fail with `this route is not open to API apps yet` and are kept for when Trakt opens them.
> Since 2026-10-31 `activities` gets 403 instead: the contract marks it limited to Trakt's own apps, and it fails with
> `activities is limited access on Trakt and not available for this API app`.

What people in your social graph watched, scrobbled or checked in to. `-t` is required; the media filters (`-genres`, `-subgenres`, `-years`, `-ratings`, `-runtimes`, `-countries`, `-certifications`, `-start_date`, `-end_date`, `-watchnow`) and `-ex` narrow the feed.
`-ignore_watched true`, `-ignore_collected true` and `-ignore_watchlisted true` leave out what you already watched, collected or watchlisted.
```console
$ ./trakt-sync users -a activities -t following -> export_users_activities_following.json
```
```console
$ ./trakt-sync users -a activities -t friends -genres drama -years 2020-2026
```
```console
$ ./trakt-sync users -a activities -t following -watchnow free -ratings 75-100 -certifications pg-13
```
```console
$ ./trakt-sync users -a activities -t friends -ignore_watched true -ignore_watchlisted true
```
##### Get month in review
```console
$ ./trakt-sync users -a month_in_review -year 2026 -month 8 -> export_users_month_in_review_2026-08.json
```
##### Get year in review
```console
$ ./trakt-sync users -a year_in_review -year 2025 -> export_users_year_in_review_2025.json
```
##### Get year in review persona (VIP only)
The watching persona a user earned for a year, with its runner-up, traits, highlights, scores, longest streak and monthly personas. `-year` is 2026 or later. A non-VIP account asking for its own persona ends with `year_in_review_persona is VIP only`.
```console
$ ./trakt-sync users -a year_in_review_persona -year 2026 -> export_users_year_in_review_persona_2026.json
```
##### Get data syncs (younify, plex, import)
> **Note:** Trakt answers `data_syncs` with 403 for API apps (since 2026-11-14; 401 from 2026-09-25 to 2026-11-04), while other OAuth
> routes work with the same token, and the other data sync actions are expected to do the same; they fail with `this route is not open to API apps yet`.

Syncs your connected apps ran for you, with added counts per section. `-t younify|plex|import` filters by the app.
```console
$ ./trakt-sync users -a data_syncs -> export_users_data_syncs.json
```
```console
$ ./trakt-sync users -a data_syncs -t import -> export_users_data_syncs_import.json
```
##### Get one data sync, and its paused or skipped items
Items are exported as Trakt stores them: keys specific to the source (e.g. from Netflix) are kept.
```console
$ ./trakt-sync users -a data_sync -i 157 -> export_users_data_sync_157.json
```
```console
$ ./trakt-sync users -a data_sync_paused -i 157 -> export_users_data_sync_paused_157.json
```
```console
$ ./trakt-sync users -a data_sync_skipped -i 157 -> export_users_data_sync_skipped_157.json
```
##### Undo a data sync
Reverses every item the sync imported (history, ratings, paused, watchlist, collection).
```console
$ ./trakt-sync users -a undo_data_sync -i 157
```
##### Plex settings, connect, servers and sync (removed)
Trakt removed `plex_connect`, `plex_servers`, `plex_server` and `plex_sync` from its API on 2026-11-18
([trakt/trakt-api#1075](https://github.com/trakt/trakt-api/issues/1075)), and `plex_settings`, `update_plex_settings`
and `plex_disconnect` on 2026-11-27 ([trakt/trakt-api#1098](https://github.com/trakt/trakt-api/issues/1098)); the live
API already answered 404 for all of them. The code behind the seven actions is removed: they send no request and stop
with a notice:
```console
$ ./trakt-sync users -a plex_settings
users -a plex_settings is removed since 2026-12-07: Trakt removed this endpoint from its API, the live API no longer serves it; no request was sent
```
##### Filter watchlist, history and list items
`watchlist`, `history` and `list_items` take the Trakt media filters: `-genres`, `-subgenres`, `-years`, `-ratings`,
`-runtimes`, `-countries`, `-certifications` (comma separated where a filter takes several values), `-start_date`, `-end_date`,
`-watchnow favorites|any|any_all|free|free_all|subscriptions|subscriptions_all` and `-languages` (language codes, comma separated).
`-parental_nudity`, `-parental_violence`, `-parental_profanity`, `-parental_alcohol` and `-parental_frightening` filter by parental guide: each takes a severity range `min-max` from 0 (none) to 3 (severe), ie: `-parental_violence 0-1`. Titles without a parental guide are left out, unless you add `-parental_include_unrated`. `activities` takes them too.
`collection` takes no media or parental filters: Trakt returns the whole collection anyway (checked live 2026-10-04) and removed them
from its API contract on 2026-11-17 ([trakt/trakt-api#1088](https://github.com/trakt/trakt-api/pull/1088)). When one is set,
`collection` does not send it and prints `users -a collection: Trakt does not filter a collection, the media filters were not sent`.
In `history`, `-start_at` and `-end_at` still set the watched-at window; `-start_date` and `-end_date` are the separate media date filters.
`watchlist` also takes `-hide <value>`, which leaves items out: `unwatched`, `collected`, `uncollected`, `rated`, `unrated`, `unreleased`, `noreleasedate`,
`ended`, `airing`, `unwatchlisted`, `listed`, `notes` or `nonotes` (one value). On 2026-10-04 the live API applied `unwatched`, `collected`, `uncollected`, `rated`,
`unrated`, `ended`, `airing`, `listed` and `notes`; the other four returned the whole list.
```console
$ ./trakt-sync users -a watchlist -t movies -genres horror -years 2020-2026
```
```console
$ ./trakt-sync users -a history -t movies -genres drama -ratings 75-100
```
```console
$ ./trakt-sync users -a watchlist -t shows -hide ended
```
```console
$ ./trakt-sync users -a list_items -u username -i 123456 -t movies -watchnow subscriptions
```
