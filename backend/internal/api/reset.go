package api

import (
	"crypto/rand"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/network"
)

// Like other appliance controls this assumes a trusted LAN. Require a
// same-origin browser request and a fresh, single-use hold challenge.
type resetHandler struct {
	wifi    network.WiFiManager
	reset   func() error
	now     func() time.Time
	mu      sync.Mutex
	token   string
	client  netip.Addr
	started time.Time
}

func (h *resetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet {
		writeJSON(w, 200, map[string]bool{"supported": h.reset != nil})
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, 405, "POST required")
		return
	}
	if h.reset == nil {
		writeError(w, 403, "Reset is unavailable on this installation.")
		return
	}
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	ip := peer.Addr().Unmap()
	scheme := "http://"
	if r.TLS != nil {
		scheme = "https://"
	}
	action := r.Header.Get("X-MasjidFrame-Reset")
	if err != nil || !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()) ||
		r.Header.Get("Origin") != scheme+r.Host || action == "" {
		writeError(w, 403, "Use the appliance on your local network.")
		return
	}
	if !h.knownHost(r) {
		writeError(w, 403, "Unrecognised hostname. Open System using the device’s local IP address.")
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	if action == "begin" {
		h.token = rand.Text()
		h.started = now
		h.client = ip
		writeJSON(w, 200, map[string]string{"token": h.token})
		return
	}
	if h.client != ip || action != h.token {
		writeError(w, 409, "Start the hold again.")
		return
	}
	h.token = ""
	if elapsed := now.Sub(h.started); elapsed < 5*time.Second || elapsed > 20*time.Second {
		writeError(w, 409, "Hold continuously for five seconds and try again.")
		return
	}
	if err := h.reset(); err != nil {
		writeError(w, 409, err.Error())
		return
	}
	writeJSON(w, 202, map[string]bool{"restarting": true})
}

// Do not accept an arbitrary DNS name just because it resolves to a LAN IP.
func (h *resetHandler) knownHost(r *http.Request) bool {
	host := strings.TrimSuffix((&url.URL{Host: r.Host}).Hostname(), ".")
	// An administrator can designate a trusted LAN alias independent of DHCP.
	alias := strings.TrimSuffix(strings.TrimSpace(os.Getenv("MASJIDFRAME_RESET_HOST")), ".")
	if alias != "" && strings.EqualFold(host, alias) {
		return true
	}
	if _, err := netip.ParseAddr(host); err == nil || host == "localhost" {
		return true
	}
	local, err := os.Hostname()
	if err == nil && (strings.EqualFold(host, local) || strings.EqualFold(host, local+".local")) {
		return true
	}
	if h.wifi == nil {
		return false
	}
	access, err := h.wifi.DeviceAccess(r.Context())
	return err == nil && access.FQDN != "" && strings.EqualFold(access.FQDN, host)
}
