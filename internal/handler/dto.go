package handler

import "github.com/mrngls/mini-go-slash/internal/links"

type createLinkRequest struct {
	URL string `json:"url"`
}

type linkResponse struct {
	Alias string `json:"alias"`
	URL   string `json:"url"`
}

func toLinkResponse(link links.Link) linkResponse {
	return linkResponse{
		Alias: link.Alias,
		URL:   link.Destination,
	}
}
