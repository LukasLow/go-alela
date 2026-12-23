# HTTP performance hypotheses

Starting point c02b5e8. These are candidates recorded before investigating the reference implementations. Numbers identify experiments, not projected gains.

1. Compile literal paths into direct dispatch tables and fall back for patterns.
2. Eliminate a redundant mux traversal for ordinary requests.
3. Resolve immutable static assets once at startup and avoid a read lock.
4. Precompute MIME, byte length and cache metadata per asset.
5. Prebuild immutable wire-ready body segments for static HTML.
6. Coalesce consecutive literal writes in generated render functions.
7. Emit typed scalar formatting instead of general formatting.
8. Scan for HTML escape bytes before allocating replacement strings.
9. Pre-size buffers from literal sizes and loop lengths.
10. Pool temporary render buffers with a strict retained-capacity limit.
11. Avoid building generic component argument maps when the call shape is known.
12. Generate specialized handlers for pages without loaders or dynamic bindings.
13. Use request-local contiguous backing storage for response header values.
14. Avoid repeated canonicalization of constant HTTP keys.
15. Generate equally strong fresh nonces with a lower-cost encoding.
16. Avoid extra request copies when threading security state through middleware.
17. Reduce small writes and header flushes for payloads above the HTTP buffer size.
18. Cache negotiated compressed variants for immutable assets only.
19. Skip redundant request parsing when raw and normalized paths are provably identical.
20. Test profile-guided Go compilation against unseen workloads and account for binary size.

Keep current security and routing semantics. Compare CPU, allocation count and full HTTP latency separately. Reject changes that depend on the fixture contents or disable protections.
