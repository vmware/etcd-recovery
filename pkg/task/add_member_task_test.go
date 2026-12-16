// Copyright (c) 2026 Broadcom. All Rights Reserved.
// Broadcom Confidential. The term "Broadcom" refers to Broadcom Inc.
// and/or its subsidiaries.

package task

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPeerURLForHost(t *testing.T) {
	tests := []struct {
		host string
		want string
	}{
		{"10.100.72.7", "https://10.100.72.7:2380"},
		{"etcd-vm1.example.com", "https://etcd-vm1.example.com:2380"},
		{"fd00::1", "https://[fd00::1]:2380"},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			got := peerURLForHost(tt.host)
			require.Equal(t, tt.want, got)
			// The host must round-trip through extractIPFromPeerURL so that
			// isKnownHost matches it against hosts.json.
			require.Equal(t, tt.host, extractIPFromPeerURL(got))
		})
	}
}
