package romm

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client handles communication with a RomM server.
type Client struct {
	BaseURL    string
	APIToken   string
	HTTPClient *http.Client
}

// NewClient initializes a new RomM API client.
func NewClient(baseURL, apiToken string) *Client {
	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		APIToken: apiToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// DeviceRegisterRequest represents the payload to register a device.
type DeviceRegisterRequest struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Platform     string   `json:"platform"`
	Capabilities []string `json:"capabilities"`
}

// DeviceResponse represents the registered device response from RomM.
type DeviceResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

// RegisterDevice registers the Analogue Pocket device with RomM.
func (c *Client) RegisterDevice(name string) (*DeviceResponse, error) {
	reqBody := DeviceRegisterRequest{
		Name:         name,
		Type:         "handheld",
		Platform:     "analogue_pocket",
		Capabilities: []string{"push_pull"},
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/devices", c.BaseURL)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("device registration failed (%d): %s", resp.StatusCode, string(b))
	}

	var dev DeviceResponse
	if err := json.NewDecoder(resp.Body).Decode(&dev); err != nil {
		return nil, err
	}
	return &dev, nil
}

// SaveFileMeta contains metadata for a local save file.
type SaveFileMeta struct {
	FileName     string    `json:"file_name"`
	PlatformSlug string    `json:"platform_slug"`
	CoreName     string    `json:"core_name"`
	HashSHA1     string    `json:"sha1"`
	ModifiedAt   time.Time `json:"modified_at"`
	Size         int64     `json:"size"`
}

// SyncNegotiateRequest is sent to RomM to evaluate local vs remote save state.
type SyncNegotiateRequest struct {
	DeviceID int            `json:"device_id"`
	Saves    []SaveFileMeta `json:"saves"`
}

// SyncAction represents an action determined by RomM's sync negotiator.
type SyncAction struct {
	FileName     string `json:"file_name"`
	PlatformSlug string `json:"platform_slug"`
	Action       string `json:"action"` // "upload", "download", "conflict", "noop"
	RemoteSaveID int    `json:"remote_save_id,omitempty"`
	DownloadURL  string `json:"download_url,omitempty"`
}

// SyncNegotiateResponse is the response from RomM with instructions for each save.
type SyncNegotiateResponse struct {
	Actions []SyncAction `json:"actions"`
}

// NegotiateSync queries RomM to determine which saves to download or upload.
func (c *Client) NegotiateSync(deviceID int, localSaves []SaveFileMeta) (*SyncNegotiateResponse, error) {
	reqBody := SyncNegotiateRequest{
		DeviceID: deviceID,
		Saves:    localSaves,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/sync/negotiate", c.BaseURL)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("sync negotiation failed (%d): %s", resp.StatusCode, string(b))
	}

	var res SyncNegotiateResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ROMItem represents a game in RomM.
type ROMItem struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	FileName string `json:"file_name"`
	Platform string `json:"platform_slug"`
	Size     int64  `json:"fs_size"`
}

// ListROMs fetches available ROMs for a specific platform.
func (c *Client) ListROMs(platformSlug string) ([]ROMItem, error) {
	url := fmt.Sprintf("%s/api/roms?platform_slug=%s", c.BaseURL, platformSlug)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIToken)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list roms failed (%d): %s", resp.StatusCode, string(b))
	}

	var roms []ROMItem
	if err := json.NewDecoder(resp.Body).Decode(&roms); err != nil {
		return nil, err
	}
	return roms, nil
}

// DownloadFile downloads a stream from RomM.
func (c *Client) DownloadFile(downloadURL string) (io.ReadCloser, error) {
	fullURL := downloadURL
	if !strings.HasPrefix(fullURL, "http://") && !strings.HasPrefix(fullURL, "https://") {
		fullURL = fmt.Sprintf("%s%s", c.BaseURL, downloadURL)
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIToken)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// CalculateSHA1 computes the SHA-1 hex string of byte content.
func CalculateSHA1(data []byte) string {
	h := sha1.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}
