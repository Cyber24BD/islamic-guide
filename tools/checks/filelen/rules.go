package main

// Rules for R1 live in scan.go (single source of truth for both the CLI and tests).
// This file documents the contract and exposes small helpers used by tests and tools.

const (
	// MaxLines is the hard cap defined in docs/STRUCTURE.md §1 R1.
	MaxLines = 500
	// SoftBudget is the advisory threshold after which authors should split a file.
	SoftBudget = 350
)

// OverSoftBudget reports whether a line count has crossed the soft budget.
func OverSoftBudget(lines int) bool { return lines > SoftBudget }
