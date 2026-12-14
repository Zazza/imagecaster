package serverclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxServerResponseBodySize = 10 * 1024 * 1024

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type ProcessStatus struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	PID      int    `json:"pid,omitempty"`
	Uptime   string `json:"uptime,omitempty"`
	Restarts int    `json:"restarts"`
	Category string `json:"category,omitempty"`
}

type HealthResult struct {
	Healthy   bool   `json:"healthy"`
	LatencyMs int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type GPUInfo struct {
	Name        string `json:"name,omitempty"`
	MemoryTotal int    `json:"memory_total_mb,omitempty"`
	MemoryUsed  int    `json:"memory_used_mb,omitempty"`
	MemoryFree  int    `json:"memory_free_mb,omitempty"`
	Utilization int    `json:"utilization_percent,omitempty"`
	Available   bool   `json:"available"`
}

type InstallStatus struct {
	Key        string `json:"key"`
	Installed  bool   `json:"installed"`
	Installing bool   `json:"installing"`
	Progress   string `json:"progress"`
	Error      string `json:"error,omitempty"`
	Version    string `json:"version,omitempty"`
}

type ServerModels struct {
	SDCheckpoint string   `json:"sd_checkpoint,omitempty"`
	LLMRunning   []string `json:"llm_running,omitempty"`
}

type ServerStatus struct {
	Processes map[string]ProcessStatus `json:"processes"`
	Health    map[string]HealthResult  `json:"health"`
	GPU       GPUInfo                  `json:"gpu"`
	Installs  map[string]InstallStatus `json:"installs"`
	Models    ServerModels             `json:"models"`
}

type ModelInfo struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Extension string `json:"extension,omitempty"`
}

type LLMModelInfo struct {
	Name string `json:"name"`
	Size string `json:"size,omitempty"`
}

func sanitizePathSegment(s string) error {
	if strings.Contains(s, "/") || strings.Contains(s, "\\") || strings.Contains(s, "..") {
		return fmt.Errorf("invalid path segment: %q", s)
	}
	return nil
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) SetBaseURL(url string) {
	c.baseURL = strings.TrimRight(url, "/")
}

func (c *Client) GetBaseURL() string {
	return c.baseURL
}

func (c *Client) ProxyURLs() (sdURL, llmURL string) {
	base := c.baseURL
	sdURL = base + "/api/sd"
	llmURL = base + "/api/llm"
	return
}

func (c *Client) HealthCheck() error {
	resp, err := c.httpClient.Get(c.baseURL + "/")
	if err != nil {
		return fmt.Errorf("server unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) GetStatus() (*ServerStatus, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/server/status")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("server status: status %d", resp.StatusCode)
	}

	var status ServerStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, err
	}
	return &status, nil
}

func (c *Client) GetModels(modelType string) ([]ModelInfo, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/server/models/" + modelType)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("list %s models: status %d", modelType, resp.StatusCode)
	}

	var models []ModelInfo
	if err := json.NewDecoder(resp.Body).Decode(&models); err != nil {
		return nil, err
	}
	return models, nil
}

func (c *Client) GetLLMModels() ([]LLMModelInfo, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/server/models/llm")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("list llm models: status %d", resp.StatusCode)
	}

	var models []LLMModelInfo
	if err := json.NewDecoder(resp.Body).Decode(&models); err != nil {
		return nil, err
	}
	return models, nil
}

func (c *Client) DownloadModel(modelType, url, filename string) error {
	if err := sanitizePathSegment(filename); err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"url": url, "filename": filename})
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/models/"+modelType, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("download failed: %s", errResp["error"])
		}
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) DeleteModel(modelType, filename string) error {
	if err := sanitizePathSegment(filename); err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodDelete, c.baseURL+"/api/server/models/delete/"+modelType+"/"+filename, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxServerResponseBodySize))
		if err := json.Unmarshal(body, &errResp); err == nil {
			return fmt.Errorf("delete failed: %s", errResp["error"])
		}
		return fmt.Errorf("delete failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) PullLLMModel(name string) error {
	body, _ := json.Marshal(map[string]string{"name": name})
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/models/llm", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("pull failed: %s", errResp["error"])
		}
		return fmt.Errorf("pull failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) DeleteLLMModel(name string) error {
	if err := sanitizePathSegment(name); err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodDelete, c.baseURL+"/api/server/models/delete/llm/"+name, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxServerResponseBodySize))
		if err := json.Unmarshal(body, &errResp); err == nil {
			return fmt.Errorf("delete failed: %s", errResp["error"])
		}
		return fmt.Errorf("delete failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) StartProcess(name string) error {
	if err := sanitizePathSegment(name); err != nil {
		return err
	}
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/start/"+name, "", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("start failed: %s", errResp["error"])
		}
		return fmt.Errorf("start failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) StopProcess(name string) error {
	if err := sanitizePathSegment(name); err != nil {
		return err
	}
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/stop/"+name, "", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("stop failed: %s", errResp["error"])
		}
		return fmt.Errorf("stop failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) RestartProcess(name string) error {
	if err := sanitizePathSegment(name); err != nil {
		return err
	}
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/restart/"+name, "", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("restart failed: %s", errResp["error"])
		}
		return fmt.Errorf("restart failed: status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) Install(key string) error {
	if err := sanitizePathSegment(key); err != nil {
		return err
	}
	resp, err := c.httpClient.Post(c.baseURL+"/api/server/install/"+key, "", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("install failed: %s", errResp["error"])
		}
		return fmt.Errorf("install failed: status %d", resp.StatusCode)
	}
	return nil
}

type ServerInfo struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Status   string   `json:"status"`
	Features []string `json:"features"`
}

const ServerName = "Imagecaster Server"

var RequiredFeatures = []string{"sdcpp", "download_stream", "sd_jobs"}

var probeHTTPClient = &http.Client{Timeout: 3 * time.Second}

func Probe(baseURL string) (*ServerInfo, error) {
	resp, err := probeHTTPClient.Get(strings.TrimRight(baseURL, "/") + "/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var info ServerInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&info); err != nil {
		return nil, err
	}
	if info.Name != ServerName {
		return nil, fmt.Errorf("not an Imagecaster server: %q", info.Name)
	}
	return &info, nil
}

func (i *ServerInfo) MissingFeatures() []string {
	have := map[string]bool{}
	for _, f := range i.Features {
		have[f] = true
	}
	var missing []string
	for _, f := range RequiredFeatures {
		if !have[f] {
			missing = append(missing, f)
		}
	}
	if !have["llamacpp"] {
		missing = append(missing, "llamacpp")
	}
	return missing
}

func (c *Client) ProcessLogs(name string, lines int) ([]string, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("server not configured")
	}
	endpoint := fmt.Sprintf("%s/api/server/logs/%s?lines=%d", c.baseURL, url.PathEscape(name), lines)
	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("server unreachable: %w", err)
	}
	defer resp.Body.Close()
	var body struct {
		Logs  []string `json:"logs"`
		Error string   `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	if resp.StatusCode != http.StatusOK {
		if decodeErr == nil && body.Error != "" {
			return nil, fmt.Errorf("server: %s", body.Error)
		}
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("read logs: %w", decodeErr)
	}
	if body.Logs == nil {
		body.Logs = []string{}
	}
	return body.Logs, nil
}

func (c *Client) LLMCapabilities(name string) ([]string, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("server not configured")
	}
	payload, err := json.Marshal(map[string]string{"model": name})
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Post(c.baseURL+"/api/llm/api/show", "application/json", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("server unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("show %s: status %d", name, resp.StatusCode)
	}
	var body struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("show %s: %w", name, err)
	}
	return body.Capabilities, nil
}
