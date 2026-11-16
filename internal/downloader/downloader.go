package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"gh-release/internal/model"
)

type ProgressFunc func(downloaded, total int)

type Downloader struct {
	client *http.Client
	dir    string
}

func New(dir string) *Downloader {
	return &Downloader{
		client: http.DefaultClient,
		dir:    dir,
	}
}

func (d *Downloader) Download(
	ctx context.Context,
	asset model.Asset,
	progress ProgressFunc,
) (string, error) {
	if err := os.MkdirAll(d.dir, 0755); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		asset.DownloadURL,
		nil,
	)
	if err != nil {
		return "", err
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: %s", resp.Status)
	}

	name := filepath.Base(asset.Name)
	path := filepath.Join(d.dir, name)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var downloaded int

	buf := make([]byte, 32*1024)

	for {
		n, readErr := resp.Body.Read(buf)

		if n > 0 {
			written, writeErr := file.Write(buf[:n])
			downloaded += (written)

			if progress != nil {
				progress(downloaded, int(resp.ContentLength))
			}

			if writeErr != nil {
				return "", writeErr
			}

			if written != n {
				return "", io.ErrShortWrite
			}
		}

		if readErr == io.EOF {
			break
		}

		if readErr != nil {
			return "", readErr
		}
	}

	if err := file.Sync(); err != nil {
		return "", err
	}

	return path, nil
}
