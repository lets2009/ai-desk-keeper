//go:build windows

package supervisor

import (
	"context"

	"github.com/lets2009/ai-remote-keeper/internal/config"
	"github.com/lets2009/ai-remote-keeper/internal/state"
)

// copilotOnce: Copilot CLI needs a pseudo-terminal (ConPTY) on Windows,
// which remotekeeper does not support yet.
func (s *Supervisor) copilotOnce(ctx context.Context, in config.Instance) bool {
	s.store.Update(in.Name, func(st *state.Instance) {
		st.Agent, st.Dir = in.Agent, in.Dir
		st.LastError = "copilot instances are not supported on Windows yet"
		st.Hint = "use macOS or Linux for copilot, or disable this instance"
	})
	return true
}
