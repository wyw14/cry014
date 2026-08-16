package domain

import "strings"

func IdempotencyScope(archiveID, actorID, operation, key string) string {
	parts := []string{archiveID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
