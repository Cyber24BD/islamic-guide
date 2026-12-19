package app

import "context"

// wire registers every feature module. Feature wiring is added milestone by
// milestone in wire_features.go; core engines (AI, MCP, backup) are wired in
// their own files.
func (rt *Runtime) wire(ctx context.Context) error {
	if err := rt.wireFeatures(ctx); err != nil {
		return err
	}
	return nil
}

// wireFeatures is extended as feature packages are implemented.
func (rt *Runtime) wireFeatures(ctx context.Context) error {
	_ = ctx
	return nil
}
