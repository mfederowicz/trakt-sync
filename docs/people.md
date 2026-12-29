#### People:
```console
$ ./trakt-sync people -a updates -start_date 2024-10-13
```
```console
$ ./trakt-sync people -a updated_ids -start_date 2024-10-13
```
```console
$ ./trakt-sync people -a summary -i john-wayne
```
The export holds the `biography` and a short `summary` (two or three sentences) as plain text. The API contract lists both under `-ex full`, but on 2026-10-14 the live API sent them without `-ex` too. `-ex full,markdown` returns both with markdown links to the movies and shows they mention:
```console
$ ./trakt-sync people -a summary -i john-wayne -ex full,markdown
```
With `-ex full`, `social_ids` holds `twitter`, `facebook`, `instagram`, `tiktok`, `youtube`, `wikidata` and `wikipedia`; `wikipedia_language` is the language of the `wikipedia` page. `-language` picks that page's language (falls back to the base language, then English); a malformed code is rejected by Trakt with a `400`:
```console
$ ./trakt-sync people -a summary -i john-wayne -ex full -language pt-br
```
```console
$ ./trakt-sync people -a movies -i john-wayne
```
```console
$ ./trakt-sync people -a shows -i john-wayne
```
##### Show episode credits
The episodes of one show a person is credited on, sorted by season then episode, without specials. Each item has
`characters` (acting roles, empty for crew only), `jobs` (crew jobs by department, empty for acting only) and the
`episode`. `-show` takes the show's Trakt ID, slug or IMDB ID. All pages are fetched (paging follows `per_page` and
`pages_limit`); `-ex full` adds episode details:
```console
$ ./trakt-sync people -a show_episodes -i bryan-cranston -show breaking-bad
```
```console
$ ./trakt-sync people -a lists -i john-wayne
```
```console
$ ./trakt-sync people -a lists -i john-wayne -t official -s likes
```
`-t` is one of: `all`, `personal` (default), `official`, `watchlist`, `favorites`.
`-s` is one of: `popular` (default), `likes`, `comments`, `items`, `added`, `updated`.

The Trakt API currently returns no lists for any person on this route (checked 2026-10-01, again 2026-10-31), so the export is `[]`.
Deprecated since 2026-10-20: the Trakt API contract marks the endpoint deprecated because lists no longer hold people. `people -a lists` still sends its request and prints a deprecation notice first; it may stop working.
##### Refresh person metadata (removed)
Trakt dropped this endpoint from its API contract on 2026-10-13, and the live API answers 404 since 2026-11-20.
The code behind `people -a refresh` is removed: it sends no request and stops with a notice:
```console
$ ./trakt-sync people -a refresh -i john-wayne
people -a refresh is removed since 2026-12-07: Trakt removed this endpoint from its API, the live API no longer serves it; no request was sent
```
##### Report a person
```console
$ ./trakt-sync people -a report -i john-wayne -r metadata -message "birthday is wrong"
```
`-r` is one of: `duplicate`, `remove`, `data_refresh`, `metadata`, `adult`, `language`, `spam`, `tmdb`, `other`.
##### Follow a person (VIP only)
Follow an actor, director, writer or creator. The export holds `followed_at` and the `person`; following someone again keeps the original date.
`followable` in `people -a summary` says whether a person can be followed. Without Trakt VIP the action stops with an error:
```console
$ ./trakt-sync people -a follow -i bryan-cranston
```
##### Unfollow a person
Works without VIP. Trakt answers the same when you did not follow the person:
```console
$ ./trakt-sync people -a unfollow -i bryan-cranston
```
