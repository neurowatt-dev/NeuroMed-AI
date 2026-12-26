package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"

	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

type downloadCounter struct {
	progress *Progress
	done     int64
	total    int64
}

func (d *downloadCounter) Write(raw []byte) (int, error) {
	d.done += int64(len(raw))
	detail := fmt.Sprintf("%.1f MB", float64(d.done)/1e6)
	if d.total > 0 {
		detail = fmt.Sprintf("%.1f / %.1f MB", float64(d.done)/1e6, float64(d.total)/1e6)
	}
	d.progress.SetStep(STEP_DOWNLOAD, detail)
	return len(raw), nil
}

func (p *Progress) Download(ctx context.Context, url, want string, output io.Writer) error {
	p.SetStep(STEP_DOWNLOAD, "")
	p.Add("GET " + url)
	resp, err := go_pkg_http.GETStream(ctx, nil, url, map[string]string{"User-Agent": configs.APP_NAME})
	if err != nil {
		return msg.Wrap(msg.Unavailable, "go_pkg_http: GETStream", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return msg.New(msg.Unavailable, "go_pkg_http: GETStream "+url, "HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(output, sum, &downloadCounter{progress: p, total: resp.ContentLength}), resp.Body); err != nil {
		return msg.Wrap(msg.Unavailable, "io: Copy", url, err)
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != want {
		return msg.New(msg.Upstream, "download "+url, "sha256 mismatch: want %q, got %q", want, got)
	}
	p.Add("sha256 " + want)
	return nil
}
