//go:build !linux

package certs

// hasDefaultACL is always false off Linux: RelaxKeyACLMask does nothing there.
func hasDefaultACL(string) bool { return false }
