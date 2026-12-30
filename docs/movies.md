#### Movies:
```console
$ ./trakt-sync movies -a trending
```
```console
$ ./trakt-sync movies -a popular
```
##### Get the most favorited movies
```console
$ ./trakt-sync movies -a favorited -period daily
```
```console
$ ./trakt-sync movies -a favorited -period weekly
```
```console
$ ./trakt-sync movies -a favorited -period monthly
```
```console
$ ./trakt-sync movies -a favorited -period all
```
##### Get the most played movies
```console
$ ./trakt-sync movies -a played -period daily
```
```console
$ ./trakt-sync movies -a played -period weekly
```
```console
$ ./trakt-sync movies -a played -period monthly
```
```console
$ ./trakt-sync movies -a played -period all
```
##### Get the most watched movies
```console
$ ./trakt-sync movies -a watched -period daily
```
```console
$ ./trakt-sync movies -a watched -period weekly
```
```console
$ ./trakt-sync movies -a watched -period monthly
```
```console
$ ./trakt-sync movies -a watched -period all
```
##### Get the most collected movies
```console
$ ./trakt-sync movies -a collected -period daily
```
```console
$ ./trakt-sync movies -a collected -period weekly
```
```console
$ ./trakt-sync movies -a collected -period monthly
```
```console
$ ./trakt-sync movies -a collected -period all
```
##### Get the most anticipated movies
```console
$ ./trakt-sync movies -a anticipated
```
##### Get anticipated movie recommendations
Needs your login (OAuth). Returns unreleased movies ranked for your taste, at most 100 in total, each with a `score` and its `released` date (`YYYY-MM-DD`, left out when Trakt does not know it yet). `followed_people` lists the people you follow who worked on the title, with their `roles` (`acting`, `directing`, `writing` or `creating`), and is empty when there are none. Takes no filters or `-ex`; paging follows `per_page` and `pages_limit`.
```console
$ ./trakt-sync movies -a anticipated_recommendations -> export_movies_anticipated_recommendations.json
```
##### Hot and streaming movies (removed)
Trakt removed the `hot` and `streaming` charts from its API on 2026-11-17 (the live API already answered 404,
[trakt/trakt-api#1074](https://github.com/trakt/trakt-api/issues/1074)). The code behind both actions is removed: they
send no request and stop with a notice:
```console
$ ./trakt-sync movies -a hot
movies -a hot is removed since 2026-12-07: Trakt removed this endpoint from its API, the live API no longer serves it; no request was sent
```
##### Filter the movie lists
`trending`, `popular`, `anticipated`, `watched`, `played`, `collected` and `favorited` take the Trakt media filters:
`-genres`, `-subgenres`, `-years`, `-ratings`, `-runtimes`, `-countries`, `-certifications` (comma separated where a
filter takes several values), `-start_date`, `-end_date`,
`-watchnow favorites|any|any_all|free|free_all|subscriptions|subscriptions_all` and
`-status` (`released`, `in production`, `post production`, `planned`, `rumored`, `canceled`; comma separated).
They also take `-languages` (language codes, comma separated), `-imdb_ratings` (range, for example `8.0-10.0`),
`-rt_meters` and `-rt_user_meters` (Rotten Tomatoes ranges, for example `90-100`).
`-parental_nudity`, `-parental_violence`, `-parental_profanity`, `-parental_alcohol` and `-parental_frightening` filter by parental guide: each takes a severity range `min-max` from 0 (none) to 3 (severe), ie: `-parental_violence 0-1`. Titles without a parental guide are left out, unless you add `-parental_include_unrated`. The live API applied all five on `movies -a popular` (checked 2026-10-31).
`trending`, `popular` and `anticipated` also take `-theme <name>`, a seasonal theme such as `halloween` or `christmas`: Trakt turns it into filters for the list, a filter you set yourself wins over it, and an unknown theme is ignored.
```console
$ ./trakt-sync movies -a popular -theme halloween
```
On these actions `-start_date` is a filter; on `updates` and `updated_ids` it stays the date to list changes from.
```console
$ ./trakt-sync movies -a trending -genres action,drama -years 2020-2026 -ratings 75-100
```
```console
$ ./trakt-sync movies -a anticipated -status "in production,post production"
```
```console
$ ./trakt-sync movies -a popular -countries us -certifications pg-13 -watchnow subscriptions
```
```console
$ ./trakt-sync movies -a popular -languages pl -imdb_ratings 7.0-10.0 -rt_meters 80-100
```
```console
$ ./trakt-sync movies -a anticipated -start_date 2026-01-01 -end_date 2026-12-31
```
```console
$ ./trakt-sync movies -a watched -period monthly -genres horror
```
##### Get the weekend box office
```console
$ ./trakt-sync movies -a boxoffice
```
##### Get recenty updated movies
```console
$ ./trakt-sync movies -a updates -start_date YYYY-MM-DD
```
##### Get recenty updated movie Trakt IDs
```console
$ ./trakt-sync movies -a updated_ids -start_date YYYY-MM-DD
```
##### Get a movie
```console
$ ./trakt-sync movies -a summary -i tron-legacy-2010
```
##### Get all movie aliases
```console
$ ./trakt-sync movies -a aliases -i tron-legacy-2010
```
##### Get all movie releases
```console
$ ./trakt-sync movies -a releases -i tron-legacy-2010 -country us
```
##### Get all movie translations
```console
$ ./trakt-sync movies -a translations -i tron-legacy-2010 -language es
```
##### Get all movie comments
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s newest
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s oldest
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s likes
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s replies
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s highest
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s lowest
```
```console
$ ./trakt-sync movies -a comments -i tron-legacy-2010 -s plays
```
##### Get lists containing the movie
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s popular
```
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s likes
```
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s comments
```
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s items
```
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s added
```
```console
$ ./trakt-sync movies -a lists -i tron-legacy-2010 -t all -s updated
```
##### Get all people for movie
```console
$ ./trakt-sync movies -a people -i tron-legacy-2010
```
`-ex markdown` adds markdown links to the movies and shows mentioned in the person biographies.
```console
$ ./trakt-sync movies -a people -i tron-legacy-2010 -ex full,markdown
```
##### Get movie ratings
```console
$ ./trakt-sync movies -a ratings -i tron-legacy-2010
```
##### Get related movies
```console
$ ./trakt-sync movies -a related -i tron-legacy-2010
```
`-personalized` asks Trakt to re-order the related movies toward your taste. Trakt applies it only for VIP accounts and ignores it for everyone else.
```console
$ ./trakt-sync movies -a related -i tron-legacy-2010 -personalized
```
##### Get movies stats
```console
$ ./trakt-sync movies -a stats -i tron-legacy-2010
```
```console
$ ./trakt-sync movies -a sentiments -i tron-legacy-2010 -> export_movies_sentiments_tron-legacy-2010.json
```
##### Get movies studios
```console
$ ./trakt-sync movies -a studios -i tron-legacy-2010
```
##### Get users watching right now
```console
$ ./trakt-sync movies -a watching -i tron-legacy-2010
```
##### Get where to watch
```console
$ ./trakt-sync movies -a watchnow -i tron-legacy-2010 -country us -> export_movies_watchnow_tron-legacy-2010.json
```
```console
$ ./trakt-sync -ex streaming_ranks movies -a watchnow -i tron-legacy-2010 -country us -links tvos,direct,android,webos
```
`-links` adds provider links (any of `tvos`, `direct`, `android`, `webos`); `-ex streaming_ranks` adds the JustWatch rank.
```console
$ ./trakt-sync movies -a justwatch_links -i tron-legacy-2010 -country pl -> export_movies_justwatch_links_tron-legacy-2010.json
```
`watchnow` and `justwatch_links` need `-country` (2 character code) and are marked Limited Access by Trakt;
an API app without access gets a limited access error.
##### Get all videos
```console
$ ./trakt-sync movies -a videos -i tron-legacy-2010
```
##### Refresh movie metadata (removed)
Trakt dropped this endpoint from its API contract on 2026-10-13, and the live API answers 404 since 2026-11-20.
The code behind `movies -a refresh` is removed: it sends no request and stops with a notice:
```console
$ ./trakt-sync movies -a refresh -i tron-legacy-2010
movies -a refresh is removed since 2026-12-07: Trakt removed this endpoint from its API, the live API no longer serves it; no request was sent
```
```console
$ ./trakt-sync movies -a refresh_justwatch -i tron-legacy-2010
```
`refresh_justwatch` is VIP only.
```console
$ ./trakt-sync movies -a report -i tron-legacy-2010 -r runtime -message "runtime is 125 min"
```
`-r` is one of: `duplicate`, `remove`, `data_refresh`, `metadata`, `adult`, `runtime`, `language`, `spam`, `tmdb`, `other`.

