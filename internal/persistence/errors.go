// Package persistence defines errors shared by independently stored datasets.
package persistence

import "errors"

// ErrDurabilityUncertain means a file was replaced but directory sync failed.
var ErrDurabilityUncertain = errors.New("cache durability uncertain")
