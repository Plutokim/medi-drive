**Q1:** In `bulk_complete`, multiple goroutines write to `lastErr`. What SPECIFIC bug can occur? (Hint: it's not just "lost errors")

Specific bug is data race that can result in torn write. In Go error is interface value that internally contains two components: type information and data information. Updating interface value is not guaranteed to be atomic. When multiple goroutines write to lastErr concurrently its type information may come from one error while its data information comes from another. This can cause panic or unpredicted behavior. Also concurrent writes can overwrite previously stored errors resulting in lost error information.

**Q2:** In `transfer_order`, if `Update` succeeds but `CreateAuditLog` fails:
- What is the state of the database?
- How would you fix this using the Plan pattern?

1) If update succeeds but CreateAuditLog fails database will be in inconsistent state:
- order belongs to new customer.
- corresponding audit log is missing.
This violates atomicity because business operation is only partially completed.
2) To fix this using Plan pattern both repository methods should return mutations instead of executing database operations immediately. UC combines these mutations into single Plan and passes it to apply method. Repository executes all mutations within single transaction. If both operations succeed transaction is committed. If either operation fails transaction is rolled back. This guarantees that order transfer and audit log creation either succeed together or are not persisted at all.

**Q3:** The domain method `Complete` accepts `context.Context` and `*sql.DB`. Why is this a violation? What's the correct signature?

Domain layer should contain business logic and business rules without depending on infrastructure. Accepting *sql.DB directly couples domain entity to database. Accepting context.Context is also unnecessary in this case because completing order is in-memory business operation.
Correct signature is: func (o *Order) Complete() error
Domain method should only validate current order status and perform state transition. This separation makes domain logic independent, reusable and easier for testing.

**Q4:** This code ignores the error from Retrieve:
```go
source, _ := uc.repo.Retrieve(ctx, req.FromAccountID)
```
Besides "source could be nil", what ELSE could go wrong that this hides?

Ignoring error hides actual reason why retrieving the entity failed. Besides possibility of source being nil this can hide:
- database connection failures
- query execution or data scanning errors
- context cancellation or deadline expiration
- entity that does not exist
UC may continue executing business logic using invalid or partially retrieved data potentially causing incorrect state changes or data corruption.