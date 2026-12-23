# Server-sent-event subscriber and reconnect scope

Status: Partial

A subscriber can receive another user's state if the app exposes a shared stream without filtering, or if reconnect resumes the wrong stream.

## Current behavior

The browser helper opens same-origin event URLs and closes subscriptions removed from the DOM. The built-in Store sends its snapshot and coalesced field changes to each connection. Subscriber-specific fields and replay history belong to the application. [Browser subscriptions](../../pkg/client/live.js), [snapshot streaming](../../pkg/live/store.go)

## Release decision

Authenticate private subscriptions, choose the correct state scope per subscriber, and send a fresh snapshot or implement authorized event replay on reconnect.

## Verification

Verify with two test users and a disconnect/reconnect sequence. Confirm each subscriber receives only the data its current permissions allow.
