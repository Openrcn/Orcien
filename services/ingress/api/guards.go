package api

import "orcn/core"

// RequireChatTask keeps chat traffic on chat-capable deployments. An empty task
// is treated as legacy/unknown and left to the runtime; embedding and reranker
// routes are rejected before any upstream work happens.
func RequireChatTask(task string) *Error {
	switch core.NormalizeModelTask(core.ModelTask(task)) {
	case core.TaskTextGeneration, core.TaskMultimodal:
		return nil
	default:
		return UnsupportedTask()
	}
}
