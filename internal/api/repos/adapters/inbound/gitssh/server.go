package gitssh

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	domainrepos "github.com/starleapstudio/ai-devops/internal/api/repos/domain"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

const gitTimeout = 10 * time.Minute

// SSHAuth resolves a presented public key fingerprint to a user.
type SSHAuth interface {
	AuthenticateSSHFingerprint(ctx context.Context, fingerprint string) (domainauth.User, error)
}

// GitRepos authorizes Git SSH access and returns the bare repository path.
type GitRepos interface {
	AuthorizeGitSSH(ctx context.Context, userID int64, projectKey, repoName string, write bool) (absPath string, err error)
}

// PushNotifier is invoked after a successful receive-pack with changed branch tips.
type PushNotifier interface {
	OnGitPush(ctx context.Context, projectKey, repoName string, branchTips map[string]string)
}

// TipReader snapshots branch tips for push detection.
type TipReader interface {
	BranchTips(absPath string) (map[string]string, error)
}

// Handler serves Git pack commands on authenticated SSH sessions.
type Handler struct {
	Auth  SSHAuth
	Repos GitRepos
	Push  PushNotifier
	Tips  TipReader
}

// Server is a Git SSH listener.
type Server struct {
	Addr    string
	HostKey ssh.Signer
	Git     *Handler

	mu sync.Mutex
	ln net.Listener
}

// Listen binds the TCP address. Call Serve after a successful Listen.
func (s *Server) Listen() error {
	if s.HostKey == nil {
		return errors.New("ssh host key missing")
	}
	if s.Git == nil {
		return errors.New("ssh git handler missing")
	}
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.ln = ln
	s.mu.Unlock()
	return nil
}

// AddrString returns the bound address (useful when listening on :0).
func (s *Server) AddrString() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return s.Addr
	}
	return s.ln.Addr().String()
}

// Serve accepts connections until Close.
func (s *Server) Serve() error {
	s.mu.Lock()
	ln := s.ln
	s.mu.Unlock()
	if ln == nil {
		return errors.New("ssh server not listening")
	}
	cfg := s.sshConfig()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handleConn(conn, cfg)
	}
}

// ListenAndServe binds and serves.
func (s *Server) ListenAndServe() error {
	if err := s.Listen(); err != nil {
		return err
	}
	return s.Serve()
}

// Close stops accepting new connections.
func (s *Server) Close() error {
	s.mu.Lock()
	ln := s.ln
	s.ln = nil
	s.mu.Unlock()
	if ln == nil {
		return nil
	}
	return ln.Close()
}

func (s *Server) sshConfig() *ssh.ServerConfig {
	cfg := &ssh.ServerConfig{
		PublicKeyCallback: s.Git.publicKeyCallback,
	}
	cfg.AddHostKey(s.HostKey)
	return cfg
}

func (h *Handler) publicKeyCallback(conn ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
	if h == nil || h.Auth == nil {
		return nil, domain.ErrUnauthorized
	}
	fp := ssh.FingerprintSHA256(key)
	u, err := h.Auth.AuthenticateSSHFingerprint(context.Background(), fp)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	if !domainauth.AcceptGitSSHUsername(conn.User(), u.Username) {
		return nil, domain.ErrUnauthorized
	}
	return &ssh.Permissions{
		Extensions: map[string]string{
			"user-id":  strconv.FormatInt(u.ID, 10),
			"username": u.Username,
		},
	}, nil
}

func (s *Server) handleConn(nConn net.Conn, cfg *ssh.ServerConfig) {
	defer nConn.Close()
	_ = nConn.SetDeadline(time.Now().Add(gitTimeout + time.Minute))
	conn, chans, reqs, err := ssh.NewServerConn(nConn, cfg)
	if err != nil {
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(reqs)
	for newCh := range chans {
		if newCh.ChannelType() != "session" {
			_ = newCh.Reject(ssh.UnknownChannelType, "only session channels are supported")
			continue
		}
		ch, requests, err := newCh.Accept()
		if err != nil {
			continue
		}
		go s.Git.handleSession(conn, ch, requests)
	}
}

func (h *Handler) handleSession(conn *ssh.ServerConn, ch ssh.Channel, requests <-chan *ssh.Request) {
	defer ch.Close()
	userID, _ := strconv.ParseInt(conn.Permissions.Extensions["user-id"], 10, 64)
	username := conn.Permissions.Extensions["username"]
	for req := range requests {
		switch req.Type {
		case "env":
			_ = req.Reply(true, nil)
		case "exec":
			cmd, ok := parseExecPayload(req.Payload)
			if !ok {
				_ = req.Reply(false, nil)
				return
			}
			_ = req.Reply(true, nil)
			status := h.runExec(userID, cmd, ch)
			sendExit(ch, status)
			return
		case "shell", "pty-req":
			_ = req.Reply(req.Type == "pty-req", nil)
			if req.Type == "shell" {
				_, _ = fmt.Fprintf(ch.Stderr(), "Hi %s! You've successfully authenticated, but AI DevOps does not provide shell access.\n", username)
				sendExit(ch, 1)
				return
			}
		default:
			if req.WantReply {
				_ = req.Reply(false, nil)
			}
		}
	}
}

func parseExecPayload(payload []byte) (string, bool) {
	if len(payload) < 4 {
		return "", false
	}
	n := binary.BigEndian.Uint32(payload[:4])
	if int(n) > len(payload)-4 {
		return "", false
	}
	return string(payload[4 : 4+n]), true
}

func (h *Handler) runExec(userID int64, raw string, ch ssh.Channel) uint32 {
	parsed, err := domainrepos.ParseGitSSHCommand(raw)
	if err != nil {
		_, _ = fmt.Fprintf(ch.Stderr(), "unsupported command\n")
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()

	abs, err := h.Repos.AuthorizeGitSSH(ctx, userID, parsed.ProjectKey, parsed.RepoName, parsed.NeedsWrite())
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_, _ = fmt.Fprintf(ch.Stderr(), "repository not found\n")
			return 1
		}
		_, _ = fmt.Fprintf(ch.Stderr(), "forbidden\n")
		return 1
	}

	var before map[string]string
	if parsed.NeedsWrite() && h.Push != nil && h.Tips != nil {
		before, _ = h.Tips.BranchTips(abs)
	}

	gitVerb := "upload-pack"
	if parsed.NeedsWrite() {
		gitVerb = "receive-pack"
	}
	cmd := exec.CommandContext(ctx, "git", gitVerb, abs)
	cmd.Stdin = ch
	cmd.Stdout = ch
	cmd.Stderr = ch.Stderr()
	waitErr := cmd.Run()
	if waitErr != nil {
		log.Printf("gitssh %s %s/%s: %v", gitVerb, parsed.ProjectKey, parsed.RepoName, waitErr)
	}

	status := uint32(0)
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			status = uint32(ee.ExitCode())
		} else {
			status = 1
		}
	}

	if parsed.NeedsWrite() && status == 0 && h.Push != nil && h.Tips != nil {
		after, err := h.Tips.BranchTips(abs)
		if err != nil {
			log.Printf("gitssh tips after push %s/%s: %v", parsed.ProjectKey, parsed.RepoName, err)
		} else {
			changed := diffTips(before, after)
			if len(changed) > 0 {
				h.Push.OnGitPush(context.Background(), parsed.ProjectKey, parsed.RepoName, changed)
			}
		}
	}
	return status
}

func diffTips(before, after map[string]string) map[string]string {
	if after == nil {
		return nil
	}
	if before == nil {
		before = map[string]string{}
	}
	changed := map[string]string{}
	for name, sha := range after {
		prev, ok := before[name]
		if !ok || prev != sha {
			changed[name] = sha
		}
	}
	return changed
}

func sendExit(ch ssh.Channel, status uint32) {
	_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
}
