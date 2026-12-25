package sshclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// ExecOptions 远程命令执行参数。
type ExecOptions struct {
	Command   string
	Workdir   string
	Timeout   time.Duration
	MaxOutput int
}

// ExecResult 远程命令执行结果。
type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	TimedOut bool   `json:"timed_out"`
}

// ExecCommand 在已建立的 SSH 客户端上执行单条非交互式命令，带超时控制与输出截断。
func ExecCommand(client *ssh.Client, opt ExecOptions) (ExecResult, error) {
	if client == nil {
		return ExecResult{ExitCode: -1}, errors.New("SSH 客户端未初始化")
	}
	cmdText := strings.TrimSpace(opt.Command)
	if cmdText == "" {
		return ExecResult{ExitCode: -1}, errors.New("执行命令不能为空")
	}
	if strings.TrimSpace(opt.Workdir) != "" {
		cmdText = fmt.Sprintf("cd %s && %s", quoteShellArg(strings.TrimSpace(opt.Workdir)), cmdText)
	}

	timeout := opt.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	maxOut := opt.MaxOutput
	if maxOut <= 0 {
		maxOut = 65536
	}

	session, err := client.NewSession()
	if err != nil {
		return ExecResult{ExitCode: -1}, fmt.Errorf("创建 SSH Session 失败: %w", err)
	}
	defer session.Close()

	var stdoutBuf, stderrBuf limitedBuffer
	stdoutBuf.limit = maxOut
	stderrBuf.limit = maxOut
	session.Stdout = &stdoutBuf
	session.Stderr = &stderrBuf

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- session.Run(cmdText)
	}()

	var runErr error
	timedOut := false
	select {
	case runErr = <-done:
	case <-ctx.Done():
		timedOut = true
		_ = session.Signal(ssh.SIGKILL)
		_ = session.Close()
		runErr = <-done
	}

	res := ExecResult{
		Stdout:   stdoutBuf.String(),
		Stderr:   stderrBuf.String(),
		ExitCode: 0,
		TimedOut: timedOut,
	}
	if stdoutBuf.truncated {
		res.Stdout += "\n... [stdout 已截断]"
	}
	if stderrBuf.truncated {
		res.Stderr += "\n... [stderr 已截断]"
	}

	if timedOut {
		res.ExitCode = -1
		return res, fmt.Errorf("命令执行超时（超过 %s）", timeout)
	}
	if runErr != nil {
		var exitErr *ssh.ExitError
		if errors.As(runErr, &exitErr) {
			res.ExitCode = exitErr.ExitStatus()
			return res, nil
		}
		res.ExitCode = -1
		return res, fmt.Errorf("执行 SSH 命令失败: %w", runErr)
	}
	return res, nil
}

// ReadFile 通过 SFTP 读取目标 Linux 机器上的指定文件（限大小）。
func ReadFile(client *ssh.Client, remotePath string, maxBytes int64) (string, error) {
	sc, err := sftp.NewClient(client)
	if err != nil {
		return "", fmt.Errorf("建立 SFTP 会话失败: %w", err)
	}
	defer sc.Close()

	f, err := sc.Open(remotePath)
	if err != nil {
		return "", fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer f.Close()

	if maxBytes <= 0 {
		maxBytes = 1 << 20 // 1MB
	}
	buf := make([]byte, maxBytes+1)
	n, err := f.Read(buf)
	if err != nil && err.Error() != "EOF" {
		if n == 0 {
			return "", fmt.Errorf("读取远程文件失败: %w", err)
		}
	}
	content := buf[:n]
	if int64(len(content)) > maxBytes {
		content = content[:maxBytes]
	}
	return string(content), nil
}

// WriteFile 通过 SFTP 写入目标 Linux 机器上的指定文件。
func WriteFile(client *ssh.Client, remotePath string, content []byte) error {
	sc, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("建立 SFTP 会话失败: %w", err)
	}
	defer sc.Close()

	f, err := sc.Create(remotePath)
	if err != nil {
		return fmt.Errorf("创建远程文件失败: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(content); err != nil {
		return fmt.Errorf("写入远程文件失败: %w", err)
	}
	return nil
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	origLen := len(p)
	if b.limit <= 0 {
		return b.buf.Write(p)
	}
	remaining := b.limit - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return origLen, nil
	}
	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return origLen, nil
	}
	return b.buf.Write(p)
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}
