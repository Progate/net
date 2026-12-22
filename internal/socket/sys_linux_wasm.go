// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package socket

import "syscall"

// Linux on wasm32 uses the generic 32-bit ABI with 64-bit time.
const (
	sysRECVMMSG = syscall.SYS_RECVMMSG_TIME64
	sysSENDMMSG = syscall.SYS_SENDMMSG
)
