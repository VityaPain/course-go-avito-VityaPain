package transaction

type TransactionOptions struct {
	IsolationLevel *string
	AccessMode     *string
	DeferrableMode *string
}
