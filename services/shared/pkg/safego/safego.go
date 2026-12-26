// Package safego wraps detached background goroutines with panic recovery.
//
// gin.Recovery() only protects the request-handling goroutine — it has no
// effect on a `go func(){...}()` spawned from inside a handler or at startup.
// An unrecovered panic in one of those detached goroutines terminates the
// entire process, taking every in-flight request on that instance down with
// it, not just the one background operation that misbehaved. This has always
// been avoidable per-callsite with a manual defer/recover, but the pattern
// was applied inconsistently across the codebase — Go wraps it once so every
// caller gets it for free.
package safego

import "log"

// Go runs fn in a new goroutine, recovering any panic so it can't crash the
// process. name identifies the goroutine in the recovery log line — pass
// something that traces back to the call site (e.g. "search-index-agent",
// "sigil-pending-reaper").
//
// Use this for any fire-and-forget background work: search indexing,
// best-effort notifications, cache warmers, periodic sweeps, startup
// migrations run after the HTTP server is already accepting traffic. Don't
// use it as a substitute for proper error handling on work the caller
// actually waits for — it only prevents a crash, it doesn't make the failed
// operation succeed.
func Go(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[safego] recovered panic in %q: %v", name, r)
			}
		}()
		fn()
	}()
}
