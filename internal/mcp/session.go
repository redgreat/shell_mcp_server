package mcp

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Session 绑定特定 AccessKey 的 MCP 会话，防止跨密钥复用 session_id。
type Session struct {
	ID           string
	AccessKeyID  uint
	UserID       *uint
	ClientIP     string
	SendCh       chan []byte // 仅 SSE 会话使用；Streamable HTTP 会话为 nil
	CreatedAt    time.Time
	LastActiveAt time.Time
}

// SessionManager 管理 MCP 会话生命周期（内存态，支持过期回收）。
type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	ttl      time.Duration
}

func NewSessionManager(ttl time.Duration) *SessionManager {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &SessionManager{
		sessions: make(map[string]*Session),
		ttl:      ttl,
	}
}

// Create 创建一个绑定到指定 AccessKey 的新会话。
func (m *SessionManager) Create(caller *CallerContext, withSSEChannel bool) *Session {
	now := time.Now()
	s := &Session{
		ID:           uuid.NewString(),
		AccessKeyID:  caller.AccessKeyID,
		UserID:       caller.UserID,
		ClientIP:     caller.ClientIP,
		CreatedAt:    now,
		LastActiveAt: now,
	}
	if withSSEChannel {
		s.SendCh = make(chan []byte, 64)
	}
	m.mu.Lock()
	m.purgeExpiredLocked(now)
	m.sessions[s.ID] = s
	m.mu.Unlock()
	return s
}

// Validate 校验 session_id 是否存在、未过期且归属于同一 AccessKeyID。
func (m *SessionManager) Validate(sessionID string, accessKeyID uint) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("MCP 会话不存在或已过期")
	}
	if time.Since(s.LastActiveAt) > m.ttl {
		delete(m.sessions, sessionID)
		return nil, fmt.Errorf("MCP 会话已过期")
	}
	if s.AccessKeyID != accessKeyID {
		return nil, fmt.Errorf("MCP 会话与当前访问密钥不匹配")
	}
	s.LastActiveAt = time.Now()
	return s, nil
}

// Remove 删除指定会话。
func (m *SessionManager) Remove(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, sessionID)
}

// PushSSE 向指定 SSE 会话推送消息。
func (m *SessionManager) PushSSE(sessionID string, payload []byte) error {
	m.mu.RLock()
	s, ok := m.sessions[sessionID]
	m.mu.RUnlock()
	if !ok || s.SendCh == nil {
		return fmt.Errorf("SSE 会话不存在")
	}
	select {
	case s.SendCh <- payload:
		return nil
	default:
		return fmt.Errorf("SSE 发送队列已满")
	}
}

func (m *SessionManager) purgeExpiredLocked(now time.Time) {
	for id, s := range m.sessions {
		if now.Sub(s.LastActiveAt) > m.ttl {
			delete(m.sessions, id)
		}
	}
}
