package main

// Memory tuning for the headless daemon. Gopeed's default build lets the Go
// runtime keep a large heap reserve; for a background downloader we prefer
// lower steady-state RSS over raw throughput, so we run the GC more often and
// cap the soft heap limit. Both can be overridden with the standard
// GOGC / GOMEMLIMIT env vars.

import (
	"os"
	"runtime/debug"
)

func init() {
	if os.Getenv("GOGC") == "" {
		// default is 100; 50 trades a little CPU for a smaller resident heap
		debug.SetGCPercent(50)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		// soft limit; the runtime GCs harder as the heap approaches it.
		// 512 MiB is well above what typical multi-connection downloads need.
		const softLimit = 512 << 20
		debug.SetMemoryLimit(softLimit)
	}
}
