package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dmitrymack/go-course-project.git/internal/model"
)

var ErrOrderNotRegistered = errors.New("order not registered")
var ErrTooManyRequests = errors.New("too many requests")

type AccrualClient interface {
	GetOrder(ctx context.Context, number string) (model.AccrualInfo, error)
}

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{},
	}
}

func (c *Client) GetOrder(ctx context.Context, number string) (model.AccrualInfo, error) {
	endpoint := fmt.Sprintf("%s/api/orders/%s", c.baseURL, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return model.AccrualInfo{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return model.AccrualInfo{}, err
	}
	defer resp.Body.Close()

	orderInfo := model.AccrualInfo{}

	switch resp.StatusCode {
	case http.StatusOK:
		err = json.NewDecoder(resp.Body).Decode(&orderInfo)
		if err != nil {
			return model.AccrualInfo{}, err
		}
	case http.StatusNoContent:
		return model.AccrualInfo{}, ErrOrderNotRegistered
	case http.StatusTooManyRequests:
		return model.AccrualInfo{}, ErrTooManyRequests
	default:
		return model.AccrualInfo{}, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	return orderInfo, nil
}
