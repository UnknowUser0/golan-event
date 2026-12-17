package svc

import (
	"net/http"
	"os"
	"time"
)

// Healthcheck exits the process when args ask for "healthcheck": it probes
// this container's own /readyz. Service images are distroless (no shell, no
// curl), so the binary is its own compose/k8s probe. Call it first in main.
func Healthcheck(args []string) {
	if len(args) == 0 || args[0] != "healthcheck" {
		return
	}
	addr := envOr("HTTP_ADDR", ":8080")
	if addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get("http://" + addr + "/readyz")
	if err != nil {
		os.Exit(1)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}
	os.Exit(0)
}
