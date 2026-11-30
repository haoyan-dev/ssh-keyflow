package pake

import "syscall"

// connectionResets are the errors of a peer that reset the connection.
var connectionResets = []error{syscall.ECONNRESET, syscall.WSAECONNRESET, syscall.WSAECONNABORTED}
