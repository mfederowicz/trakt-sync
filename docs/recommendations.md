#### Recommendations:
##### Hide movie recommendations:
```console
$ ./trakt-sync recommendations -a movies -i black-bag-2025 -hide
```
##### Movies recommendations:
```console
$ ./trakt-sync recommendations -a movies
```
```console
$ ./trakt-sync recommendations -a movies -ignore_collected true -ignore_watchlisted true
```
Skip movies you already watched, based on the last 30 days of activity:
```console
$ ./trakt-sync recommendations -a movies -ignore_watched true -watch_window 30
```
##### Hide show recommendations:
```console
$ ./trakt-sync recommendations -a shows -i wellington-paranormal -hide
```
##### Shows recommendations:
```console
$ ./trakt-sync recommendations -a shows
```
```console
$ ./trakt-sync recommendations -a shows -ignore_collected false -ignore_watchlisted false
```
```console
$ ./trakt-sync recommendations -a shows -ignore_watched true -watch_window 30
```
##### People to follow (VIP only):
Up to 24 actors, directors, writers and creators you may want to follow (`people -a follow` follows one), without the people you already follow or hid.
`source` is `taste` when the list is based on what you watched and `popular` when there is too little history. The filters below do not apply to `-a people`.
Without Trakt VIP the action stops with an error:
```console
$ ./trakt-sync recommendations -a people
```
##### Hide and unhide a recommended person (VIP only):
`-unhide` works only with `-a people`:
```console
$ ./trakt-sync recommendations -a people -i bryan-cranston -hide
```
```console
$ ./trakt-sync recommendations -a people -i bryan-cranston -unhide
```
##### Extended info:
`-ex full` adds the extended fields of each movie or show (`language`, `genres`, `overview`, `runtime`, `rating`, ...) to the export.
```console
$ ./trakt-sync recommendations -a movies -ex full
```
##### Filter the recommendations:
`-a movies` and `-a shows` take the Trakt media filters: `-genres`, `-subgenres`, `-years`, `-ratings`, `-runtimes`, `-countries`,
`-certifications` (comma separated where a filter takes several values), `-start_date`, `-end_date` and
`-watchnow favorites|any|any_all|free|free_all|subscriptions|subscriptions_all`.
`-languages` (language codes, comma separated) filters them too.
`-parental_nudity`, `-parental_violence`, `-parental_profanity`, `-parental_alcohol` and `-parental_frightening` filter by parental guide: each takes a severity range `min-max` from 0 (none) to 3 (severe), ie: `-parental_violence 0-1`. Titles without a parental guide are left out, unless you add `-parental_include_unrated`.
`-theme <name>` applies a seasonal theme such as `halloween` or `christmas`: Trakt turns it into filters for the recommendations, a filter you set yourself wins over it, and an unknown theme is ignored.
```console
$ ./trakt-sync recommendations -a movies -genres horror -years 2020-2026
```
```console
$ ./trakt-sync recommendations -a shows -watchnow subscriptions -ratings 75-100
```
