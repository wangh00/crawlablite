package projectsync

import _ "embed"

// ClientSource is a single, dependency-free, versioned client. Embedding keeps
// downloads consistent with the server binary without a second deployment path.
//
//go:embed client.py
var ClientSource []byte
