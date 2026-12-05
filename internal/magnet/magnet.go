package magnet

import (
	"fmt"
	"net/url"
	"strings"
)

func Build(infohash, name string, trackers []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "magnet:?xt=urn:btih:%s", infohash)
	if name != "" {
		fmt.Fprintf(&b, "&dn=%s", url.QueryEscape(name))
	}
	for _, tr := range trackers {
		if strings.TrimSpace(tr) == "" {
			continue
		}
		fmt.Fprintf(&b, "&tr=%s", url.QueryEscape(tr))
	}
	return b.String()
}
