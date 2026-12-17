//go:build linux

package certs

import "syscall"

// hasDefaultACL reports whether dir carries a POSIX default ACL, read from the
// extended attribute the kernel stores it in. Any error (no such attribute, no
// ACL support, missing directory) means no.
func hasDefaultACL(dir string) bool {
	n, err := syscall.Getxattr(dir, "system.posix_acl_default", nil)
	return err == nil && n > 0
}
