package domain

import "strings"

func IdempotencyScope(archiveID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
