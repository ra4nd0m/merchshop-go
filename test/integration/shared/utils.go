package integration_test_shared

import (
	"fmt"
	"time"
)

func UniqueUsername(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
