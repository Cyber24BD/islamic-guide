//go:build android

package platform

// LocalServerSupported is false on Android: the local HTTP/MCP server is disabled.
func LocalServerSupported() bool { return false }
