# Automatic conversation titles

After the first completed turn, submit its user text to an allowlisted model with a short deadline. Bound the returned title length and account for model usage. Update only the scoped conversation whose title still equals its initial value. A title failure must leave the settled turn intact.
Test a concurrent manual rename and a provider timeout.
