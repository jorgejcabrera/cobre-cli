package storage

// Bucket represents a storage bucket resource in the domain.
// The infrastructure layer maps this to the concrete provider (e.g. S3).
type Bucket struct {
	Name string
	Team string
}
