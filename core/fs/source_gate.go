package fs

import "sync"

// SourceGate coordinates actual filesystem operations only. In particular, a
// slow legacy HTTP upload must not hold an exclusive lifecycle lock while its
// body is arriving. Project sync owns this lock for its snapshot/release, while
// ordinary file services take it only for their finite disk operation.
var SourceGate sync.RWMutex
