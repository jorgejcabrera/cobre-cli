package queue

// Queue represents a message queue resource in the domain.
// The infrastructure layer maps this to the concrete provider (e.g. SQS).
type Queue struct {
	Name    string
	IsFIFO  bool
	DLQName string // optional dead-letter queue name
	Team    string
}
