//go:build !android

package platform

// LocalServerSupported reports whether the loopback HTTP/MCP server may bind on
// this platform. Desktop binds 127.0.0.1 only; Android disables it because other
// apps on the device could reach the port.
func LocalServerSupported() bool { return true }
