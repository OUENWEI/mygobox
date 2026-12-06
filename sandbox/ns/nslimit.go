package ns

import "syscall"

func Mandatory(attr *syscall.SysProcAttr, rootfsPath string) {
	attr.Cloneflags |= syscall.CLONE_NEWPID
	attr.Cloneflags |= syscall.CLONE_NEWUTS
	attr.Cloneflags |= syscall.CLONE_NEWIPC
	attr.Cloneflags |= syscall.CLONE_NEWNS
	attr.Chroot = rootfsPath
}

func ApplyNetworkPolicy(attr *syscall.SysProcAttr, allowNetwork bool) {
	if !allowNetwork {
		attr.Cloneflags |= syscall.CLONE_NEWNET
	}
}

func ApplyUserIsolation(attr *syscall.SysProcAttr, hostUid, hostGid int) {
	attr.Cloneflags |= syscall.CLONE_NEWUSER
	attr.UidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: hostUid, Size: 1}}
	attr.GidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: hostGid, Size: 1}}
}
