package errors

import "errors"

var ErrNoServers = errors.New("no healthy servers available")