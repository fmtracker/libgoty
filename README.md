# libgoty

Client for [femme](https://github.com/fmtracker/femme), fmtracker's API, written in
[goty](https://github.com/MARCROCK22/goty). It is a port of
[libgo](https://github.com/fmtracker/libgo) with the same API, for programs of goty and of Go. It has
no dependencies outside the standard library.

```sh
goty get github.com/fmtracker/libgoty # or go get
```

The package is called `fmtracker`:

```go
import fmtracker "github.com/fmtracker/libgoty"

client := fmtracker.NewClient("https://fm.example.com", fmtracker.WithToken(token))?
```

- `client.WithToken(token)` returns a copy for another user. Copies share connections, so a program
  that serves many accounts can make one per call.
- `WithAPIKey(clientID)` raises the rate limit of reads made without a token.
- Without `WithHTTPClient`, requests time out after 30 seconds.
- The client never retries, and treats redirects as errors.

## Usage

The examples are in goty. In Go, everything has the same names, and `f()?` is an `if err != nil`.

Submit a play:

```go
result := client.SubmitScrobbles(ctx, fmtracker.Submission{
	Artist:     "Portishead",
	Title:      "Roads",
	ListenedAt: fmtracker.Timestamp{Time: started},
})?
```

Go through a user's history, which is fetched page by page as needed:

```go
for scrobble, err := range client.Scrobbles(ctx, "alice", fmtracker.HistoryOptions{}) {
	err?
	fmt.Println($"{scrobble.Artist.Name} - {scrobble.Track.Title}")
}
```

Sign users in to your app, on a device without a browser:

```go
oauth := client.OAuth(clientID)
device := oauth.StartDevice(ctx, fmtracker.ScopeScrobble)?
fmt.Println($"Go to {device.VerificationURI} and type {device.UserCode}")
token := oauth.WaitDevice(ctx, device)?
```

or through the browser, with `NewAuthCodeFlow`, `AuthCodeURL` and `Exchange`. See the
[examples](example_test.gty).

`client.ListenBrainz()` and `client.Lastfm(apiKey)` speak those protocols, for programs that already
do.

## Errors

Every failed response is an `*fmtracker.Error` with the status, the server's code and message, and
how long to wait when the server says so.

```go
match client.Profile(ctx, "alice") {
	(profile, nil)                              => { fmt.Println(profile.Plays) },
	(_, fmtracker.ErrNotFound)                  => { fmt.Println("no such user, or a private one") },
	(_, e *fmtracker.Error) if e.RetryAfter > 0 => { time.Sleep(e.RetryAfter) },
	(_, err)                                    => { return err },
}
```

## Development

The code is in the `.gty` files. The `.go` file next to each one is its translation, for the programs
that import the library: never edit it. After a change:

```sh
goty test ./...
goty vet ./...
goty fmt ./...
goty export ./... # writes the .go files; CI fails if they are not up to date
```

Tests run in GitHub Actions, in three layers:

- `*_test.gty`: the client against made-up responses. They run with goty and, as Go, with the oldest
  version that `go.mod` allows and the newest.
- `internal/contract`: the client against a copy of femme's
  [`openapi.yaml`](https://github.com/fmtracker/femme/blob/main/openapi/openapi.yaml). It fails when
  the document has something the client does not. It is a module of its own, for its dependencies, so
  it uses the `.go` files of the client: run `goty export ./...` before it.
- `integration_test.gty`: the client against a real femme, built at the commit that
  [`ci.yml`](.github/workflows/ci.yml) names.

To follow a change in femme's API, update that commit and the copy of `openapi.yaml`, and make the
tests pass again.

## License

[MIT](LICENSE)
