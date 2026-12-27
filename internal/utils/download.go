package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var client = &http.Client{
	Timeout: 10 * time.Second,
}

func DownloadFile(url string, dest string) (response *http.Response, err error) {
	// Stage the download beside its destination so a failed response cannot
	// truncate an installed addon or leave a partial asar in the install cache.
	// A temporary directory lets the file retain the usual os.Create permissions.
	dir, err := os.MkdirTemp(filepath.Dir(dest), ".bdcli-download-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) //nolint:errcheck

	staged := filepath.Join(dir, "download")
	out, err := os.Create(staged)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		_ = out.Close()
		return nil, err
	}
	req.Header.Add("User-Agent", "BetterDiscord/cli")
	req.Header.Add("Accept", "application/octet-stream")

	resp, err := client.Do(req)
	if err != nil {
		_ = out.Close()
		return resp, err
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		_ = out.Close()
		return resp, fmt.Errorf("bad status code: %s", resp.Status)
	}

	_, copyErr := io.Copy(out, resp.Body)
	bodyErr := resp.Body.Close()
	fileErr := out.Close()
	if copyErr != nil {
		return resp, copyErr
	}
	if bodyErr != nil {
		return resp, bodyErr
	}
	if fileErr != nil {
		return resp, fileErr
	}

	if info, statErr := os.Stat(dest); statErr == nil {
		if err := os.Chmod(staged, info.Mode().Perm()); err != nil {
			return resp, err
		}
	} else if !os.IsNotExist(statErr) {
		return resp, statErr
	}

	return resp, os.Rename(staged, dest)
}

func DownloadJSON[T any](url string) (T, error) {
	var data T

	// Setup the request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return data, err
	}
	req.Header.Add("User-Agent", "BetterDiscord/cli")

	// Get the data
	resp, err := client.Do(req)
	if err != nil {
		return data, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	// Check server response
	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("bad status: %s", resp.Status)
	}

	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&data)
	if err != nil {
		return data, err
	}

	return data, nil
}
