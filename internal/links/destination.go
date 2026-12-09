package links

import (
	"errors"
	"net/url"
	"regexp"
)

var ErrInvalidDestination = errors.New("invalid destination")

var ErrInvalidAlias = errors.New("invalid alias")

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

func validateAlias(alias string) error {
	var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !aliasPattern.MatchString(alias) || alias == "" {
		return ErrInvalidAlias
	}
	return nil
}
