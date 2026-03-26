package database

// Table represents a database table resource in the domain.
// The infrastructure layer maps this to the concrete provider (e.g. DynamoDB).
type Table struct {
	Name         string
	PartitionKey string
	SortKey      string // optional
	BillingMode  string // PAY_PER_REQUEST | PROVISIONED
	Team         string
}
