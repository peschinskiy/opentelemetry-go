// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

//go:build linux

package resource

import "strings"

// inContainer reports whether the process runs in a container, as proposed in
// https://github.com/open-telemetry/semantic-conventions/issues/4437: container
// runtimes bind-mount /etc/hostname, /etc/hosts and /etc/resolv.conf from a
// per-container directory named after a 64-character hexadecimal container or
// sandbox ID. On a host, these files are not mount points.
func inContainer(readFile fileReader) bool {
	mountinfo, err := readFile("/proc/self/mountinfo")
	if err != nil {
		return false
	}

	for line := range strings.SplitSeq(mountinfo, "\n") {
		// See proc_pid_mountinfo(5): field 4 is the root of the mount within
		// its file system, field 5 is the mount point.
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		switch fields[4] {
		case "/etc/hostname", "/etc/hosts", "/etc/resolv.conf":
		default:
			continue
		}
		for segment := range strings.SplitSeq(fields[3], "/") {
			if isContainerID(segment) {
				return true
			}
		}
	}
	return false
}

func isContainerID(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range []byte(s) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
