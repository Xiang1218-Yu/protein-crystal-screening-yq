package domain

import (
	"fmt"
	"sync/atomic"
	"time"
)

type ID string

var sequence atomic.Uint64

func NewID(prefix string) ID {
	now := time.Now().UTC().UnixNano()
	number := sequence.Add(1)
	return ID(fmt.Sprintf("%s-%d-%d", prefix, now, number))
}

func (id ID) String() string {
	return string(id)
}

func (id ID) Empty() bool {
	return id == ""
}

type Version int

func (version Version) Next() Version {
	if version < 1 {
		return 1
	}
	return version + 1
}
