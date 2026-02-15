package kafka

// Topic constants
const (
	TopicTransactionCreated = "transaction.created"
	TopicTransactionUpdated = "transaction.updated"
	TopicTransactionDeleted = "transaction.deleted"
	TopicBudgetExceeded     = "budget.exceeded"
	TopicRecurringDue       = "recurring.due"
)

// GetAllTopics returns all topic names
func GetAllTopics() []string {
	return []string{
		TopicTransactionCreated,
		TopicTransactionUpdated,
		TopicTransactionDeleted,
		TopicBudgetExceeded,
		TopicRecurringDue,
	}
}

// GetTransactionTopics returns all transaction-related topics
func GetTransactionTopics() []string {
	return []string{
		TopicTransactionCreated,
		TopicTransactionUpdated,
		TopicTransactionDeleted,
	}
}
