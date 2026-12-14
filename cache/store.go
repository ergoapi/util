package cache

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("cache: key not found")

const NoExpiration time.Duration = -1
