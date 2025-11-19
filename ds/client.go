package ds

import (
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	serverURL  string
	instanceID string
	requestID  string
	httpClient *http.Client
}

var (
	singleton *Client
	once      sync.Once
)

func New() *Client {
	once.Do(func() {
		host := os.Getenv("LARADUMPS_HOST")
		if host == "" {
			host = "http://127.0.0.1:9191"
		}

		singleton = &Client{
			serverURL:  host + "/api/dumps",
			instanceID: uuid.NewString(),
			requestID:  uuid.NewString(),
			httpClient: &http.Client{
				Timeout: 2 * time.Second,
			},
		}
	})

	return singleton
}
