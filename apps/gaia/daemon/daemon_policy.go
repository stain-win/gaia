package daemon

import (
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	"github.com/stain-win/gaia/apps/gaia/policy"
)

// The policy store shares the daemon's database handle, which LockDB closes and
// UnlockDB replaces. These wrappers hold dbLock for the whole call.

func (d *Daemon) listPolicies() ([]policy.Policy, error) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()
	if d.isLocked || d.db == nil {
		return nil, gaiaerrors.ErrDaemonLocked
	}
	return d.policyStore.ListPolicies()
}

func (d *Daemon) getPolicy(clientName string) (*policy.Policy, error) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()
	if d.isLocked || d.db == nil {
		return nil, gaiaerrors.ErrDaemonLocked
	}
	return d.policyStore.GetPolicy(clientName)
}

func (d *Daemon) setPolicy(p policy.Policy) error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()
	if d.isLocked || d.db == nil {
		return gaiaerrors.ErrDaemonLocked
	}
	return d.policyStore.SetPolicy(p)
}

func (d *Daemon) deletePolicy(clientName string) error {
	d.dbLock.Lock()
	defer d.dbLock.Unlock()
	if d.isLocked || d.db == nil {
		return gaiaerrors.ErrDaemonLocked
	}
	return d.policyStore.DeletePolicy(clientName)
}
