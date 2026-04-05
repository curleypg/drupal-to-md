package client

import (
	"io"
	"net/http"

	"github.com/ikphilip/drupal-to-md/config"
)

type DrupalClient struct {
	cfg        config.Config
	httpClient *http.Client
}

func New(cfg config.Config) *DrupalClient {
	return &DrupalClient{
		cfg:        cfg,
		httpClient: &http.Client{},
	}
}

func (c *DrupalClient) Fetch() ([]byte, error) {
	url := c.cfg.SiteURL + "/jsonapi/node/" + c.cfg.ContentType

	// Make request.
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// If needed, set Auth
	if c.cfg.Username != "" {
		req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
	}

	// Make request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}
