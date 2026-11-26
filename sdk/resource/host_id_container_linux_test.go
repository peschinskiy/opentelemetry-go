// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

//go:build linux

package resource

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mountinfo lines observed in real environments.
const (
	hostRoot = "26 1 253:1 / / rw,relatime shared:1 - ext4 /dev/root rw,discard\n"

	dockerHostname     = "1629 1618 253:17 /docker/containers/68f4a4e57fb1d725c2a399e629497870ec3bdbe19d43d890c831a7ca8d2d0470/hostname /etc/hostname rw,relatime - ext4 /dev/vdb1 rw\n"
	podmanHostname     = "1702 1690 0:45 /containers/storage/overlay-containers/dd324fb8206207957cec55e3a02efd5db3e011d0c4e6a2934e3a07bae6589802/userdata/hostname /etc/hostname rw,nosuid,nodev - tmpfs tmpfs rw\n"
	containerdHostname = "2953 2943 8:1 /var/lib/containerd/io.containerd.grpc.v1.cri/sandboxes/b73ea8629479a5f409c7bf1712fdb18fb08303a4f81b1bca0fd031e1f9163360/hostname /etc/hostname rw,relatime - ext4 /dev/sda1 rw,commit=30\n"
	crioResolvConf     = "6830 6821 0:25 /containers/storage/overlay-containers/b56bfad2248fc26c511c65c2580b0f684e364ecd67ebf2c23111b1acd0d5b556/userdata/resolv.conf /etc/resolv.conf rw,nosuid,nodev,noexec master:13 - tmpfs tmpfs rw,seclabel\n"
	kubeletHosts       = "6833 6821 252:1 /kubelet/pods/1feef843-d4fb-43f0-9ee1-b937bd3e5266/etc-hosts /etc/hosts rw,relatime - xfs /dev/mapper/container-runtime rw,seclabel\n"

	// A container host lists the root file systems of its containers.
	containerRootfsOnHost = "1650 26 0:268 / /var/lib/docker/rootfs/overlayfs/f772cc1d762bcb3b9023437cce5f1812c36f1a6313c1755321610162b82fc1e7 rw,relatime - overlay overlay rw\n"
	// A host service with systemd BindReadOnlyPaths=/etc/hostname.
	hostSelfBind = "1671 1574 253:1 /etc/hostname /etc/hostname ro,relatime shared:442 master:1 - ext4 /dev/root rw\n"
)

func mountinfoReader(content string) fileReader {
	return func(filename string) (string, error) {
		if filename != "/proc/self/mountinfo" {
			return "", errors.New("unexpected file: " + filename)
		}
		return content, nil
	}
}

func mountinfoLine(root, mountPoint string) string {
	return "1629 1618 253:17 " + root + " " + mountPoint + " rw,relatime - ext4 /dev/vdb1 rw\n"
}

func TestInContainer(t *testing.T) {
	const id = "68f4a4e57fb1d725c2a399e629497870ec3bdbe19d43d890c831a7ca8d2d0470"
	tests := []struct {
		name      string
		mountinfo string
		want      bool
	}{
		{name: "docker", mountinfo: hostRoot + dockerHostname, want: true},
		{name: "podman", mountinfo: hostRoot + podmanHostname, want: true},
		{name: "containerd sandbox", mountinfo: hostRoot + kubeletHosts + containerdHostname, want: true},
		{name: "cri-o resolv.conf", mountinfo: hostRoot + crioResolvConf + kubeletHosts, want: true},
		{name: "/etc/hosts", mountinfo: hostRoot + mountinfoLine("/containers/"+id+"/hosts", "/etc/hosts"), want: true},
		{name: "host", mountinfo: hostRoot, want: false},
		{name: "container host", mountinfo: hostRoot + containerRootfsOnHost, want: false},
		{name: "host bind-mounting its own /etc/hostname", mountinfo: hostRoot + hostSelfBind, want: false},
		{name: "pod UID is not a container ID", mountinfo: hostRoot + kubeletHosts, want: false},
		{name: "other mount point", mountinfo: hostRoot + mountinfoLine("/containers/"+id+"/hostname", "/etc/other"), want: false},
		{name: "ID with suffix", mountinfo: hostRoot + mountinfoLine("/deploy/"+id+".0/hostname", "/etc/hostname"), want: false},
		{name: "upper-case ID", mountinfo: hostRoot + mountinfoLine("/containers/68F4A4E57FB1D725C2A399E629497870EC3BDBE19D43D890C831A7CA8D2D0470/hostname", "/etc/hostname"), want: false},
		{name: "63-character ID", mountinfo: hostRoot + mountinfoLine("/containers/"+id[1:]+"/hostname", "/etc/hostname"), want: false},
		{name: "65-character ID", mountinfo: hostRoot + mountinfoLine("/containers/0"+id+"/hostname", "/etc/hostname"), want: false},
		{name: "malformed line", mountinfo: "1629 1618 253:17\n", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, inContainer(mountinfoReader(tt.mountinfo)))
		})
	}
}

func TestInContainerUnreadableMountinfo(t *testing.T) {
	assert.False(t, inContainer(readFileError))
}
