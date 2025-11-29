package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/perbu/go-sure/internal/models"
)

const (
	DefaultBaseURL = "https://app-api.production.surehub.io"
)

// Client is the SureHub API client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	email      string
	password   string
	deviceID   string
}

// NewClient creates a new SureHub API client
func NewClient(email, password string) *Client {
	return &Client{
		baseURL:  DefaultBaseURL,
		email:    email,
		password: password,
		deviceID: generateDeviceID(),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// defaultHeaders returns the default HTTP headers
func (c *Client) defaultHeaders() map[string]string {
	return map[string]string{
		"Host":             "app.api.surehub.io",
		"Connection":       "keep-alive",
		"Accept":           "application/json, text/plain, */*",
		"Accept-Encoding":  "gzip, deflate",
		"Accept-Language":  "en-US,en-GB;q=0.9",
		"Content-Type":     "application/json",
		"Origin":           "https://surepetcare.io",
		"Referer":          "https://surepetcare.io",
		"X-Requested-With": "com.sureflap.surepetcare",
		"X-Device-Id":      c.deviceID,
	}
}

// authenticate performs login and stores the token
func (c *Client) authenticate() error {
	if c.token != "" {
		return nil
	}

	loginURL := fmt.Sprintf("%s/api/auth/login", c.baseURL)
	payload := map[string]string{
		"email_address": c.email,
		"password":      c.password,
		"device_id":     c.deviceID,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal login payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, loginURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create login request: %w", err)
	}

	for k, v := range c.defaultHeaders() {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var loginResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("decode login response: %w", err)
	}

	c.token = loginResp.Data.Token
	return nil
}

// doRequest performs an authenticated HTTP request
func (c *Client) doRequest(method, path string, body interface{}) ([]byte, error) {
	if err := c.authenticate(); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s%s", c.baseURL, path)

	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	for k, v := range c.defaultHeaders() {
		req.Header.Set(k, v)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// GetDashboard returns the main dashboard with all devices, pets, households
func (c *Client) GetDashboard() (*models.Dashboard, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/me/start", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data models.Dashboard `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode dashboard: %w", err)
	}

	return &resp.Data, nil
}

// GetDevices returns all devices
func (c *Client) GetDevices() ([]models.Device, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/device", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data []models.Device `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode devices: %w", err)
	}

	return resp.Data, nil
}

// GetDevice returns a single device with status
func (c *Client) GetDevice(deviceID int) (*models.Device, error) {
	path := fmt.Sprintf("/api/device/%d?with[]=children&with[]=status&with[]=control", deviceID)
	respBody, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data models.Device `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode device: %w", err)
	}

	return &resp.Data, nil
}

// GetPets returns all pets
func (c *Client) GetPets() ([]models.Pet, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/pet?with[]=photo&with[]=position&with[]=status", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data []models.Pet `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode pets: %w", err)
	}

	return resp.Data, nil
}

// GetHouseholds returns all households
func (c *Client) GetHouseholds() ([]models.Household, error) {
	respBody, err := c.doRequest(http.MethodGet, "/api/household", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data []models.Household `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode households: %w", err)
	}

	return resp.Data, nil
}

// SetPetPosition sets a pet's location (inside or outside)
func (c *Client) SetPetPosition(petID int, where models.PetPositionWhere) (*models.PetPosition, error) {
	path := fmt.Sprintf("/api/pet/%d/position", petID)
	payload := map[string]interface{}{
		"where": int(where),
		"since": time.Now().UTC().Format(time.RFC3339),
	}

	respBody, err := c.doRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Data models.PetPosition `json:"data"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode position: %w", err)
	}

	return &resp.Data, nil
}
