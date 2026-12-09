package links

import (
	"errors"
	"net/url"
)

var ErrInvalidDestination = errors.New("invalid destination")

func validateDestination(raw string) error {
	URL, err := url.Parse(raw)
	if err != nil {
		return ErrInvalidDestination
	}
	scheme, hostname := URL.Scheme, URL.Hostname()

	switch scheme {
	case "http", "https":
		if hostname == "" {
			return ErrInvalidDestination
		}
		return nil
	default:
		return ErrInvalidDestination
	}

}
