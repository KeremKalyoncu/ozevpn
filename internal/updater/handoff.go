package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HandoffOptions drives the old instance's watchdog after it started the new binary.
type HandoffOptions struct {
	BaseURL       string // e.g. http://127.0.0.1:7777
	Token         string // shared session token (the -takeover instance reuses it)
	WantVersion   string // version the new instance must report on /api/healthz
	NeedConnected bool   // old instance was connected: new one must reach running+ready
	// KillSwitchHeld: the old instance kept its WFP session open across the handoff. It is
	// released (ReleaseKillSwitch) only once the new instance reports its own kill switch
	// active, so there is no moment without fail-closed filtering.
	KillSwitchHeld    bool
	ReleaseKillSwitch func()
	Exited            <-chan struct{} // closed when the new process exits
	Timeout           time.Duration
	Poll              time.Duration
	Client            *http.Client
}

// ErrHandoffExited is returned when the new process died during the handoff.
var ErrHandoffExited = errors.New("yeni sürüm başlarken kapandı")

// WaitHandoff returns nil once the new instance is healthy (and connected, when required).
// The kill switch is released at most once, and never on failure (caller decides).
func WaitHandoff(ctx context.Context, o HandoffOptions) error {
	if o.Timeout <= 0 {
		o.Timeout = 75 * time.Second
	}
	if o.Poll <= 0 {
		o.Poll = 250 * time.Millisecond
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 2 * time.Second}
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	t := time.NewTicker(o.Poll)
	defer t.Stop()

	ksPending := o.KillSwitchHeld
	versionSeen := false
	for {
		select {
		case <-ctx.Done():
			switch {
			case !versionSeen:
				return fmt.Errorf("yeni sürüm %s zamanında yanıt vermedi", o.WantVersion)
			case ksPending:
				return errors.New("yeni sürüm kill switch'i etkinleştiremedi")
			default:
				return errors.New("yeni sürüm bağlantıyı kuramadı")
			}
		case <-o.Exited:
			return ErrHandoffExited
		case <-t.C:
		}

		var hz struct {
			OK      bool   `json:"ok"`
			Version string `json:"version"`
		}
		if getJSON(ctx, o, "/api/healthz", &hz) != nil || !hz.OK || hz.Version != o.WantVersion {
			continue
		}
		versionSeen = true
		if !ksPending && !o.NeedConnected {
			return nil
		}
		var st struct {
			Running          bool `json:"running"`
			KillSwitchActive bool `json:"kill_switch_active"`
			SingBoxReady     bool `json:"singbox_ready"`
		}
		if getJSON(ctx, o, "/api/status", &st) != nil {
			continue
		}
		if ksPending && st.KillSwitchActive {
			// Both sessions now block; drop ours so the new runtime's own allowlist governs.
			if o.ReleaseKillSwitch != nil {
				o.ReleaseKillSwitch()
			}
			ksPending = false
		}
		if ksPending {
			continue
		}
		if !o.NeedConnected || (st.Running && st.SingBoxReady) {
			return nil
		}
	}
}

func getJSON(ctx context.Context, o HandoffOptions, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.BaseURL+path, nil)
	if err != nil {
		return err
	}
	if o.Token != "" {
		req.Header.Set("X-OzeVPN-Token", o.Token)
	}
	resp, err := o.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(out)
}
