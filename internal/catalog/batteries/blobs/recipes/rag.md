# Add a blob operation

Use the bucket from internal/platform/blob. Derive the key server-side under the authorized workspace. Keep a durable database reference to the key. Arrange cleanup only after the database transaction commits.

Exercise fileblob in a temporary directory, including partial write failure and another workspace using the same display name. Run `gobatt check`.
