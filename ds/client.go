package ds

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Config struct {
	Host        string
	Token       string
	ProjectPath string
	Workdir     string
	WSL         string
	AutoInvoke  bool
}

type Client struct {
	host        string
	token       string
	projectPath string
	workdir     string
	wsl         string
	autoInvoke  bool
	requestID   string
	httpClient  *http.Client

	mu      sync.Mutex
	lastIDs []string
	legacy  bool
}

var (
	singleton *Client
	once      sync.Once
)

func New() *Client {
	once.Do(func() {
		singleton = newClient(Config{
			Host:        os.Getenv("LARADUMPS_HOST"),
			Token:       os.Getenv("LARADUMPS_APP_TOKEN"),
			ProjectPath: os.Getenv("LARADUMPS_PROJECT_PATH"),
			Workdir:     os.Getenv("LARADUMPS_WORKDIR"),
			WSL:         os.Getenv("LARADUMPS_WSL"),
		})
	})

	return singleton
}

func Configure(cfg Config) *Client {
	c := New()
	c.mu.Lock()
	defer c.mu.Unlock()

	if cfg.Host != "" {
		c.host = strings.TrimRight(cfg.Host, "/")
	}
	if cfg.Token != "" {
		c.token = cfg.Token
	}
	if cfg.ProjectPath != "" {
		c.projectPath = cfg.ProjectPath
	}
	if cfg.Workdir != "" {
		c.workdir = cfg.Workdir
	}
	if cfg.WSL != "" {
		c.wsl = cfg.WSL
	}
	c.autoInvoke = cfg.AutoInvoke

	return c
}

func newClient(cfg Config) *Client {
	host := strings.TrimRight(cfg.Host, "/")
	if host == "" {
		host = "http://127.0.0.1:9191"
	}

	return &Client{
		host:        host,
		token:       cfg.Token,
		projectPath: cfg.ProjectPath,
		workdir:     cfg.Workdir,
		wsl:         cfg.WSL,
		autoInvoke:  cfg.AutoInvoke,
		requestID:   uuid.NewString(),
		httpClient:  &http.Client{Timeout: 2 * time.Second},
	}
}

func (c *Client) setLastIDs(ids []string) {
	c.mu.Lock()
	c.lastIDs = append([]string(nil), ids...)
	c.mu.Unlock()
}

func (c *Client) getLastIDs() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.lastIDs...)
}

func (c *Client) project() ProjectV5 {
	return ProjectV5{
		Path:      c.projectPath,
		Workdir:   c.workdir,
		WSL:       c.wsl,
		Separator: string(filepath.Separator),
	}
}

func callerSource() *SourceV5 {
	pcs := make([]uintptr, 16)
	n := runtime.Callers(2, pcs)
	if n == 0 {
		return nil
	}

	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if frame.File != "" &&
			!strings.HasPrefix(frame.Function, "github.com/laradumps/laradumps-go/ds.") &&
			!strings.HasPrefix(frame.Function, "runtime.") {
			return &SourceV5{
				File: frame.File,
				Line: frame.Line,
				Fn:   frame.Function,
			}
		}
		if !more {
			break
		}
	}

	return nil
}
