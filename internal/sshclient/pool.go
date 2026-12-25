package sshclient

import (
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type pooledConn struct {
	client   *ssh.Client
	lastUsed time.Time
}

// Pool 维护按 hostID 索引的 SSH 空闲连接池，减少高频 MCP 工具调用的握手开销。
type Pool struct {
	mu       sync.Mutex
	conns    map[uint]*pooledConn
	idleTTL  time.Duration
	stopCh   chan struct{}
}

// NewPool 创建 SSH 连接池并启动空闲连接回收协程。
func NewPool(idleTTL time.Duration) *Pool {
	if idleTTL <= 0 {
		idleTTL = 2 * time.Minute
	}
	p := &Pool{
		conns:   make(map[uint]*pooledConn),
		idleTTL: idleTTL,
		stopCh:  make(chan struct{}),
	}
	go p.reapLoop()
	return p
}

// Get 尝试从连接池取出可用连接；失效则返回 nil。
func (p *Pool) Get(hostID uint) *ssh.Client {
	p.mu.Lock()
	defer p.mu.Unlock()

	item, ok := p.conns[hostID]
	if !ok {
		return nil
	}
	delete(p.conns, hostID)
	if time.Since(item.lastUsed) > p.idleTTL {
		_ = item.client.Close()
		return nil
	}
	return item.client
}

// Put 将健康连接归还连接池。
func (p *Pool) Put(hostID uint, client *ssh.Client) {
	if client == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if old, ok := p.conns[hostID]; ok && old.client != client {
		_ = old.client.Close()
	}
	p.conns[hostID] = &pooledConn{
		client:   client,
		lastUsed: time.Now(),
	}
}

// Invalidate 主动关闭并移除指定主机的缓存连接（例如主机凭据变更时）。
func (p *Pool) Invalidate(hostID uint) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if item, ok := p.conns[hostID]; ok {
		_ = item.client.Close()
		delete(p.conns, hostID)
	}
}

// Close 关闭连接池中全部空闲连接并停止回收协程。
func (p *Pool) Close() {
	close(p.stopCh)
	p.mu.Lock()
	defer p.mu.Unlock()

	for id, item := range p.conns {
		_ = item.client.Close()
		delete(p.conns, id)
	}
}

func (p *Pool) reapLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			now := time.Now()
			p.mu.Lock()
			for id, item := range p.conns {
				if now.Sub(item.lastUsed) > p.idleTTL {
					_ = item.client.Close()
					delete(p.conns, id)
				}
			}
			p.mu.Unlock()
		}
	}
}
