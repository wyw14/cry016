package domain

import "strings"

func IdempotencyScope(pipelineID, actorID, operation, key string) string {
	parts := []string{pipelineID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
