package vrcclient

import (
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
)

type Option func(*Client)

// WithIdentify sets application identification information.
// When using the VRChat API, you must specify your application name,
// version, and contact information to identify your application.
// Contact information must be either an email address or URL.
func WithIdentify(appName, version, contact string) Option {
	return func(c *Client) {
		if !strings.Contains(contact, "@") &&
			!strings.HasPrefix(contact, "http://") &&
			!strings.HasPrefix(contact, "https://") {
			panic("contact must be either an email address or URL")
		}

		// Get library version.
		libVersion := "unknown"
		buildInfo, hasBuildInfo := debug.ReadBuildInfo()
		if hasBuildInfo {
			idx := slices.IndexFunc(buildInfo.Deps, func(m *debug.Module) bool {
				// Search for any module path ending with "vrcclient" to support searching in forks.
				return strings.HasSuffix(m.Path, "/vrcclient")
			})
			if idx >= 0 {
				libVersion = buildInfo.Deps[idx].Version
			}
		}

		c.userAgent = appName + "/" + version + " (" + contact + ")"
		c.userAgent += ", VRCClient-Go/" + libVersion + " (https://github.com/ghostiam/vrcclient)"
	}
}

func WithClient(client *http.Client) Option {
	return func(c *Client) {
		c.client = client
	}
}

func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}
