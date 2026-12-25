// Package fmtracker is a client for fmtracker's API, a listening tracker: scrobbling, statistics,
// discovery and cover art.
//
// A [Client] talks to one server. Most reads work without a token; everything else needs one, set
// with [WithToken] or, for programs that serve many accounts, per call with [Client.WithToken]. In
// goty:
//
//	client := fmtracker.NewClient("https://fm.example.com")?
//	alice := client.WithToken(aliceToken)
//
// A failed response is returned as an [*Error], which matches its [ErrorCode]:
//
//	if err is fmtracker.ErrNotFound {
//		// no such user, or a private one
//	}
//
// The client never retries. When the server says how long to wait, [Error.RetryAfter] has it.
//
// The package is written in goty, in the .gty files. The .go files next to them, which goty export
// writes, make it work in programs of plain Go too.
package fmtracker
