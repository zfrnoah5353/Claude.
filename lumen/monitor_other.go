//go:build !windows

package main

type platformMonitor struct{ state *monitorState }

func newPlatformMonitor(s *monitorState) *platformMonitor { return &platformMonitor{state: s} }

func (m *platformMonitor) stats() SysStats { return SysStats{GPUUtil: -1} }
func (m *platformMonitor) processes(self uint32, games map[uint32]bool, src map[string]bool) []ProcGroup {
	return nil
}
func (m *platformMonitor) kill(g []ProcGroup) KillResult {
	return KillResult{Err: "non pris en charge"}
}
func (m *platformMonitor) icon(path string) []byte             { return nil }
func (m *platformMonitor) startupItems() []StartupItem         { return nil }
func (m *platformMonitor) setStartup(id string, on bool) error { return nil }
func (m *platformMonitor) cleanupInfo() []CleanItem            { return nil }
func (m *platformMonitor) clean(id string) int64               { return 0 }
