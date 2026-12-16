// Copyright (c) 2025 Broadcom. All Rights Reserved.
// Broadcom Confidential. The term "Broadcom" refers to Broadcom Inc.
// and/or its subsidiaries.

package commands

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/cobra"

	"github.com/vmware/etcd-recovery/pkg/cliui"
	"github.com/vmware/etcd-recovery/pkg/config"
)

// NewCommandExecute executes command against host(s)
// Runs command against single host if user selects specific host
// Runs command against all hosts if user selects all
func NewCommandExecute() *cobra.Command {
	var userCmd string

	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Execute command against host(s)",
		Run: func(cmd *cobra.Command, args []string) {
			executeCommandFunc(cmd, args, userCmd)
		},
	}

	cmd.Flags().StringVarP(&userCmd, "command", "e", "", "command to execute against target host(s)")

	return cmd
}

func executeCommandFunc(_ *cobra.Command, _ []string, userCmd string) {
	hosts, err := config.ParseHostFromFile(configFile)
	if err != nil {
		log.Fatalf("Error parsing hosts config file: %v", err)
	}

	if len(hosts) == 0 {
		log.Fatalf("hosts.json should contain at least one Host, got: %d", len(hosts))
	}

	options := make([]string, len(hosts)+1)
	for i, h := range hosts {
		options[i] = fmt.Sprintf("%s (%s)", h.Name, h.Host)
	}

	options[len(hosts)] = "all"

	idx, _, err := cliui.Select(
		"Select the member to execute command against with:",
		options,
	)
	if err != nil {
		// user didn't select any host
		log.Fatalf("no host selected, exiting: %v", err)
	}

	if idx == len(hosts) {
		if failed := executeOnAllHosts(hosts, userCmd, executeUserCommand); len(failed) > 0 {
			log.Fatalf("Command %q failed on %d/%d hosts: %s", userCmd, len(failed), len(hosts), strings.Join(failed, ", "))
		}
	} else {
		out, err := executeUserCommand(hosts[idx], userCmd)
		if err != nil {
			log.Fatalf("Error executing command %q on host (%s: %s), output:\n %s\n error:\n %v\n", userCmd, hosts[idx].Name, hosts[idx].Host, string(out), err)
		}
		printLog("output:\n %s\n", string(out))
	}
}

// executeOnAllHosts runs command on every host, continuing past failures, and
// returns the hosts on which connecting or running the command failed.
func executeOnAllHosts(hosts []*config.Host, command string, run func(*config.Host, string) ([]byte, error)) []string {
	var failed []string
	for _, host := range hosts {
		out, err := run(host, command)
		if err != nil {
			log.Printf("Error executing command %q on host (%s: %s), output:\n %s\n error:\n %v\n", command, host.Name, host.Host, string(out), err)
			failed = append(failed, fmt.Sprintf("%s (%s)", host.Name, host.Host))
			continue
		}
		printLog("output:\n %s\n", string(out))
	}
	return failed
}

func executeUserCommand(host *config.Host, command string) ([]byte, error) {
	printLog("Connecting to host (%s: %s)\n", host.Name, host.Host)

	client, err := host.NewClient()
	if err != nil {
		return nil, fmt.Errorf("error creating client to (%s: %s): %w", host.Name, host.Host, err)
	}
	defer client.Close()

	printLog("Executing command %q on host (%s: %s)\n", command, host.Name, host.Host)
	return client.Run(command)
}
