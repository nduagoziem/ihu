// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

// Package engine manages the lifecycle of the WSL2 environment.
//
// It provides three main functionalities: booting a long-lived WSL session,
// running commands in that session, and closing the session.
//
// The interactive terminal owns its own pseudoconsole and does not share this shell.
package engine

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Session serializes commands over a persistent Bash process in the default
// distribution. Its zero value is ready to start.
type Session struct {
	wslCmd       *exec.Cmd
	input        io.WriteCloser
	outputWriter io.Closer
	reader       *bufio.Reader
	mu           sync.Mutex // Prevents concurrent writes/reads on the single shell instance
}

// Background is the shell shared by app features. Closing and restarting it
// changes the process, not the session that callers use.
var Background Session

// Start opens the background shell unless it is already running.
func (b *Session) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.wslCmd != nil {
		return nil
	}
	cmd := WSLCommand("sh", "-lc", "exec bash --noprofile --norc")

	inputPipe, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	outputReader, outputWriter := io.Pipe()
	cmd.Stdout = outputWriter
	cmd.Stderr = outputWriter

	if err := cmd.Start(); err != nil {
		_ = outputWriter.Close()
		_ = inputPipe.Close()
		return err
	}

	b.wslCmd = cmd
	b.input = inputPipe
	b.outputWriter = outputWriter
	b.reader = bufio.NewReader(outputReader)
	return nil
}

// RunCommand sends a command to the live shell session and blocks until it reads the full response.
func (b *Session) RunCommand(cmdStr string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.input == nil || b.reader == nil {
		return "", fmt.Errorf("wsl session is not running")
	}

	delimiter := "___IHU_CMD_DONE_" + randomToken() + "___"

	fmt.Fprint(b.input, cmdStr+"\n")
	fmt.Fprintf(b.input, "printf '\\n%s:%%s\\n' $?\n", delimiter)

	var outputLines []string
	exitCode := 0
	for {
		line, err := b.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", err
		}

		cleanLine := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(cleanLine, delimiter+":"); ok {
			code, err := strconv.Atoi(after)
			if err == nil {
				exitCode = code
			}
			break
		}

		outputLines = append(outputLines, line)
	}

	out := strings.TrimSpace(strings.Join(outputLines, ""))
	if exitCode != 0 {
		if out == "" {
			out = fmt.Sprintf("command exited with status %d", exitCode)
		}
		return out, errors.New(out)
	}
	return out, nil
}

// Close stops this shell, not WSL itself. It reports whether there was a shell
// to stop so disk reclamation can restore it afterwards.
func (b *Session) Close() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.wslCmd == nil {
		return false
	}

	if b.input != nil {
		_, _ = fmt.Fprint(b.input, "exit\n")
		_ = b.input.Close()
	}
	if b.outputWriter != nil {
		_ = b.outputWriter.Close()
	}

	done := make(chan error, 1)
	go func() {
		done <- b.wslCmd.Wait()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		if b.wslCmd.Process != nil {
			_ = b.wslCmd.Process.Kill()
		}
		<-done
	}

	b.wslCmd = nil
	b.input = nil
	b.outputWriter = nil
	b.reader = nil
	return true
}

// Random delimiter token generator.
func randomToken() string {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
