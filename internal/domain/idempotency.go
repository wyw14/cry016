package domain

import "strings"

func IdempotencyScope(pipelineID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
