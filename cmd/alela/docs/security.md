# Publication checks and HTTP boundaries

Run alela check --strict DIR on a clean working copy. Strict mode compares generated project files without replacing them. Run alela bundle DIR and review the diff if it reports stale output. External Makefiles may still update their own artifacts. To check for a known deployment secret use --secret-env NAME before DIR. Supply only the variable name. Inspect authored Go and external modules separately. Pattern scanning cannot establish that an artifact is secret-free.

Test the actual mounted handler, including CSP, nonces, origin handling, request limits and authorization. Keep private files out of static directories. Shared assets are public to every inheriting site. Never cache personalized or nonce-bearing HTML across requests. Keep live subscriptions scoped to authorized users.
