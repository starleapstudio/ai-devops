// Package agent is the deployable boundary for the self-hosted Agent binary (cmd/agent).
//
// Unlike cmd/api, the Agent is an outbound worker: it speaks the /agent/v1 protocol
// and does not host domain/application hexagon layers. Shared DTOs, if needed later,
// belong in pkg/ — not under internal/api.
package agent
