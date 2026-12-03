package loop

import (
	"os"
	"os/exec"
)

// putAway runs the command of TUI_QUIT_COMMAND in place of quitting, and says
// whether there was one. A client kept running behind a terminal multiplexer is
// put out of sight by q, not ended: "tmux detach-client" closes the popup it is
// shown in, and it goes on counting what is unread. Ctrl+C still ends it.
func putAway() bool {
	command := os.Getenv("TUI_QUIT_COMMAND")
	if command == "" {
		return false
	}

	cmd := exec.Command("sh", "-c", command)
	if err := cmd.Start(); err != nil {
		return false
	}

	go func() { _ = cmd.Wait() }()

	return true
}
