package app

import (
	"islamic-guide/internal/ai/guard"
)

// registerBackupSpecs adds approval text for backup_now. Creating a backup is
// additive and never overwrites data, so it has no undo handler.
func (rt *Runtime) registerBackupSpecs(grd *guard.Executor) {
	grd.Register("backup_now", guard.Spec{
		Title: "নতুন ব্যাকআপ তৈরি",
		Summary: func(args map[string]any) string {
			return "ডাটাবেস, সংযুক্তি ও সেটিংসের একটি নতুন ব্যাকআপ ফাইল তৈরি করা হবে"
		},
	})
}
