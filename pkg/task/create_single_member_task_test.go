// Copyright (c) 2026 Broadcom. All Rights Reserved.
// Broadcom Confidential. The term "Broadcom" refers to Broadcom Inc.
// and/or its subsidiaries.

package task

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// etcdClient answers the container lookup with a fixed container ID and the
// etcdctl member list with memberList.
type etcdClient struct {
	fakeClient
	memberList string
}

func (c *etcdClient) Run(cmd string) ([]byte, error) {
	switch {
	case strings.Contains(cmd, "crictl ps"):
		return []byte("abc123\n"), nil
	case strings.Contains(cmd, "member list"):
		return []byte(c.memberList), nil
	}
	return nil, nil
}

const (
	singleMemberList = `{"header":{"member_id":1},"members":[{"ID":1,"name":"a"}]}`
	multiMemberList  = `{"header":{"member_id":1},"members":[{"ID":1,"name":"a"},{"ID":2,"name":"b"}]}`
)

func TestIsSingleMemberCluster(t *testing.T) {
	id, single, err := isSingleMemberCluster(&etcdClient{memberList: singleMemberList}, "abc123")
	require.NoError(t, err)
	require.True(t, single)
	require.Equal(t, "1", id)

	id, single, err = isSingleMemberCluster(&etcdClient{memberList: multiMemberList}, "abc123")
	require.NoError(t, err)
	require.False(t, single)
	require.Equal(t, "1", id)

	_, _, err = isSingleMemberCluster(&etcdClient{memberList: "not json"}, "abc123")
	require.ErrorContains(t, err, "failed to parse etcd member list")
}

// A running etcd that is still part of a multi-member cluster, or whose
// member list cannot be read, must fail the task so that repair does not go
// on to add members.
func TestCreateSingleMemberClusterTaskAbortReturnsError(t *testing.T) {
	tests := []struct {
		name       string
		memberList string
		wantErr    string
	}{
		{"multi-member", multiMemberList, "part of a multi-member cluster"},
		{"unparsable member list", "not json", "failed to parse etcd member list"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &CreateSingleMemberClusterTask{BackupManifest: "/root/etcd.yaml"}
			_, err := task.Run(&etcdClient{memberList: tt.memberList})
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
