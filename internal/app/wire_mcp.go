package app

import (
	"context"

	"islamic-guide/internal/mcp"
	"islamic-guide/internal/platform"
)

// wireMCP creates the MCP service, mounts the bearer-protected /mcp handler on
// the loopback server (desktop only) and registers cached external tools.
func (rt *Runtime) wireMCP() error {
	disabled := !platform.LocalServerSupported() || rt.Server.Disabled()
	var audit mcp.AuditRunner
	if rt.AI != nil && rt.AI.Guard() != nil {
		audit = rt.AI.Guard()
	}
	rt.MCP = mcp.NewService(mcp.Deps{
		Store:    rt.Store,
		Secrets:  rt.Secrets,
		Bus:      rt.Bus,
		Tools:    rt.Tools,
		Audit:    audit,
		Server:   rt.Server,
		Version:  Version,
		Name:     AppName,
		Now:      rt.Now,
		Disabled: disabled,
	})
	if !disabled {
		rt.Server.SetMCPHandler(rt.MCP.Handler())
		_ = rt.MCP.EnsureToken()
	}
	rt.MCP.RegisterExternalTools()
	rt.AddStopHook(func(ctx context.Context) error {
		return rt.MCP.Close(ctx)
	})
	return nil
}
