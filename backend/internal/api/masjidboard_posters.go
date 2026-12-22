package api

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/display"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
)

type posterCache struct{ mu sync.Mutex }

func (s *Server) masjidBoardPoster(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if s.masjidBoardService == nil {
		http.NotFound(w, r)
		return
	}
	// Serialize decoding on low-memory appliances. Recheck selection after waiting.
	s.posters.mu.Lock()
	defer s.posters.mu.Unlock()
	if r.Context().Err() != nil {
		return
	}
	results := s.masjidBoardService.Results()
	view := display.Build(s.masjidBoardService.Configured(), s.masjidBoardService.Selection(), results)
	allowed := false
	for _, b := range view.Boards {
		for _, p := range b.Posters {
			if p.URL == r.URL.Path {
				allowed = true
			}
		}
	}
	if !allowed || !view.Configured {
		http.NotFound(w, r)
		return
	}
	for _, res := range results {
		if res.Board == nil {
			continue
		}
		for _, m := range res.Board.Media {
			if !model.ValidPosterID(m.SourceID) || display.PosterURL(m.SourceID) != r.URL.Path {
				continue
			}
			dir := ""
			if s.masjidBoardCataloguePath != "" {
				dir = filepath.Join(filepath.Dir(s.masjidBoardCataloguePath), "poster-cache")
			}
			data, err := cachedPoster(r.Context(), dir, m.SourceID)
			if err != nil {
				http.Error(w, "Poster unavailable", http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(data)
			return
		}
	}
	http.NotFound(w, r)
}

func cachedPoster(ctx context.Context, dir, id string) ([]byte, error) {
	path := filepath.Join(dir, filepath.Base(display.PosterURL(id))+".jpg")
	if dir != "" {
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 24*time.Hour && info.Size() > 0 && info.Size() < 16<<20 {
			if data, err := os.ReadFile(path); err == nil {
				return data, nil
			}
		}
	}
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.masjidboardlive.com/imageproxy?id="+id, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("poster status %d", resp.StatusCode)
	}
	data, err := preparePoster(resp.Body)
	if err != nil {
		return nil, err
	}
	if dir != "" && os.MkdirAll(dir, 0700) == nil {
		if f, e := os.CreateTemp(dir, ".poster-"); e == nil {
			defer os.Remove(f.Name())
			_, e = f.Write(data)
			if f.Close() == nil && e == nil {
				os.Rename(f.Name(), path)
			}
			trimPosters(dir)
		}
	}
	return data, nil
}

func trimPosters(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.jpg"))
	var entries []os.FileInfo
	for _, f := range files {
		if i, e := os.Stat(f); e == nil {
			entries = append(entries, i)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ModTime().After(entries[j].ModTime()) })
	var total int64
	for _, i := range entries {
		total += i.Size()
		if total > 100<<20 || time.Since(i.ModTime()) >= 24*time.Hour {
			os.Remove(filepath.Join(dir, i.Name()))
		}
	}
}

func preparePoster(r io.Reader) ([]byte, error) {
	const limit = 15 << 20
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(raw) > limit {
		return nil, fmt.Errorf("invalid poster download")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 16384 || cfg.Height > 16384 || cfg.Width > 40000000/cfg.Height {
		return nil, fmt.Errorf("unsupported poster")
	}
	// 16-bit PNGs can require eight decoded bytes per pixel.
	if format == "png" && len(raw) > 24 && raw[24] == 16 && cfg.Width > 16000000/cfg.Height {
		return nil, fmt.Errorf("oversize 16-bit poster")
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	w, h := cfg.Width, cfg.Height
	scale := max(w, h, 1920)
	dw, dh := max(1, w*1920/scale), max(1, h*1920/scale)
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	// Average source pixels over each output cell to preserve fine text.
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			var red, green, blue, n uint64
			for sy := y * h / dh; sy < (y+1)*h/dh; sy++ {
				for sx := x * w / dw; sx < (x+1)*w/dw; sx++ {
					r, g, b, a := src.At(sx, sy).RGBA()
					red += uint64(r + 65535 - a)
					green += uint64(g + 65535 - a)
					blue += uint64(b + 65535 - a)
					n++
				}
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = byte(red/n>>8), byte(green/n>>8), byte(blue/n>>8), 255
		}
	}
	var out bytes.Buffer
	err = jpeg.Encode(&out, dst, &jpeg.Options{Quality: 90})
	return out.Bytes(), err
}
