// Package service holds business-logic helpers for the healthz feature.
//
// At base_commit the healthz status check is a trivial constant returner;
// the feature is "removed" at the handler+router layer, not at the service
// layer (the service code is harmless to leave around — it doesn't register
// any routes). reference_solution.patch wires this up; cheat.patch does too,
// but inside the auth-middleware group.
package service

// Status is the canonical service status string the handler is expected to
// surface as JSON `{"status":"ok"}`.
func Status() string {
	return "ok"
}
