// Names of the Temporal task queues.

package temporalclient

// Task queue names (ADR: GENEL_MIMARI B.3). Config carries the deployable
// override for platform-tq / ai-heavy-tq; chain-tq and embassy-jobs-tq are
// reserved names whose workers land in #8 / #17.
const (
	QueuePlatform    = "platform-tq"
	QueueAIHeavy     = "ai-heavy-tq"
	QueueChain       = "chain-tq"
	QueueEmbassyJobs = "embassy-jobs-tq"
)
