package inspector

import (
	"context"
	"net/http"
)

type Inspector struct {
	client *http.Client
}

func NewInspector(client *http.Client) *Inspector {
	return &Inspector{client: client}
}

func (i *Inspector) Check(ctx context.Context, destination string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, destination, nil)
	if err != nil {
		return 0, err
	}
	resp, err := i.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	return resp.StatusCode, err
}
