# Payment Idempotency

## What is idempotency?

Idempotency ensures that repeating the same operation produces the same result without causing unintended side effects.

In Paysplitz, this is particularly important when processing payments.

## Why do we need it?

Imagine a user makes a payment, but the payment provider's response gets delayed.

The application might retry the request, potentially processing the same payment twice.

We prevent this using an idempotency key.

## Implementation

Each payment transaction receives a unique idempotency key.

The database enforces uniqueness on this key so that the same operation cannot be processed twice.

```sql
UNIQUE (idempotency_key)
```

## Important considerations

- Payment retries should not create duplicate transactions.
- Webhooks must be processed idempotently.
- Database constraints provide an additional layer of protection.
- External payment operations require reconciliation.

## Conclusion

Idempotency is essential for building reliable payment systems because network failures and retries are inevitable.
