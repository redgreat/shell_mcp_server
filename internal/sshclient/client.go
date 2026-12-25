package sshclient

import (
	"bytes"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// ConnectParams SSH 拨号认证参数（调用方传入已解密的明文凭据，绝不落日志）。
type ConnectParams struct {
	Host               string
	Port               int
	Username           string
	AuthType           string // password | private_key
	Password           string
	PrivateKey         string
	Passphrase         string
	HostKeyFingerprint string
	ConnectTimeout     time.Duration
	StrictHostKeyCheck bool
}

// Dial 建立一次 SSH 客户端连接。
func Dial(p ConnectParams) (*ssh.Client, string, error) {
	if p.Host == "" || p.Username == "" {
		return nil, "", fmt.Errorf("SSH 主机地址与用户名不能为空")
	}
	port := p.Port
	if port <= 0 {
		port = 22
	}
	timeout := p.ConnectTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var authMethods []ssh.AuthMethod
	switch strings.ToLower(strings.TrimSpace(p.AuthType)) {
	case "private_key":
		if strings.TrimSpace(p.PrivateKey) == "" {
			return nil, "", fmt.Errorf("私钥认证方式缺少私钥内容")
		}
		var signer ssh.Signer
		var err error
		if strings.TrimSpace(p.Passphrase) != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(p.PrivateKey), []byte(p.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(p.PrivateKey))
		}
		if err != nil {
			return nil, "", fmt.Errorf("解析 SSH 私钥失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	default:
		if p.Password == "" {
			return nil, "", fmt.Errorf("密码认证方式缺少密码")
		}
		authMethods = append(authMethods,
			ssh.Password(p.Password),
			ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = p.Password
				}
				return answers, nil
			}),
		)
	}

	var fingerprint string
	hostKeyCallback := func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		fp := ssh.FingerprintSHA256(key)
		fingerprint = fp
		if p.StrictHostKeyCheck {
			if p.HostKeyFingerprint == "" {
				return fmt.Errorf("严格 HostKey 校验已开启，但目标主机未录入指纹（远端返回 %s）", fp)
			}
			if strings.TrimSpace(p.HostKeyFingerprint) != fp {
				return fmt.Errorf("SSH HostKey 指纹不匹配（期望 %s，实际 %s）", p.HostKeyFingerprint, fp)
			}
		}
		return nil
	}

	cfg := &ssh.ClientConfig{
		User:            p.Username,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         timeout,
	}

	addr := net.JoinHostPort(p.Host, fmt.Sprintf("%d", port))
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return nil, fingerprint, fmt.Errorf("SSH 连接 %s@%s 失败: %w", p.Username, addr, err)
	}
	return client, fingerprint, nil
}

// TestConnection 执行一次轻量级 SSH 连通性测试并返回主机 uname 摘要与 HostKey 指纹。
func TestConnection(p ConnectParams) (hostname string, fingerprint string, latency time.Duration, err error) {
	start := time.Now()
	client, fp, err := Dial(p)
	if err != nil {
		return "", fp, time.Since(start), err
	}
	defer client.Close()

	res, execErr := ExecCommand(client, ExecOptions{
		Command:   "hostname && uname -sr",
		Timeout:   5 * time.Second,
		MaxOutput: 4096,
	})
	latency = time.Since(start)
	if execErr != nil {
		return "", fp, latency, execErr
	}
	return strings.TrimSpace(res.Stdout), fp, latency, nil
}

// quoteShellArg 对单参数做单引号安全转义，防止工作目录注入。
func quoteShellArg(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

var _ = bytes.TrimSpace
