// Copyright (c) 2026 Broadcom. All Rights Reserved.
// Broadcom Confidential. The term "Broadcom" refers to Broadcom Inc.
// and/or its subsidiaries.

package commands

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vmware/etcd-recovery/pkg/config"
)

// A failure on one host must not stop the command from running on the
// remaining hosts, and every failed host must be reported.
func TestExecuteOnAllHostsCollectsFailures(t *testing.T) {
	hosts := []*config.Host{
		{Name: "vm1", Host: "10.0.0.1"},
		{Name: "vm2", Host: "10.0.0.2"},
		{Name: "vm3", Host: "10.0.0.3"},
	}
	var ran []string
	run := func(h *config.Host, _ string) ([]byte, error) {
		ran = append(ran, h.Name)
		if h.Name == "vm1" || h.Name == "vm3" {
			return nil, errors.New("boom")
		}
		return []byte("ok"), nil
	}

	failed := executeOnAllHosts(hosts, "true", run)
	require.Equal(t, []string{"vm1", "vm2", "vm3"}, ran)
	require.Equal(t, []string{"vm1 (10.0.0.1)", "vm3 (10.0.0.3)"}, failed)
}

func TestExecuteOnAllHostsNoFailures(t *testing.T) {
	hosts := []*config.Host{{Name: "vm1", Host: "10.0.0.1"}}
	run := func(*config.Host, string) ([]byte, error) { return []byte("ok"), nil }
	require.Empty(t, executeOnAllHosts(hosts, "true", run))
}

// Client creation failures are returned instead of aborting the process, so
// that the "all" loop can continue with the remaining hosts.
func TestExecuteUserCommandReturnsClientError(t *testing.T) {
	_, err := executeUserCommand(&config.Host{Name: "vm1", Host: "10.0.0.1"}, "true")
	require.ErrorContains(t, err, "error creating client to (vm1: 10.0.0.1)")
}
