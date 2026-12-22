package main

import (
	"log"
	"net/http"
	"time"
)

// Only accept a dashboard of the requested mode. Never follow a redirect
// or a proxy when checking who is listening on the local port.
func running(addr string, mock bool) bool {
	c := &http.Client{
		Timeout:       1500 * time.Millisecond,
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := c.Head("http://" + addr + "/")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	mode := "live"
	if mock {
		mode = "mock"
	}
	return res.StatusCode == 200 && res.Header.Get("X-ComputeHub-Dashboard") == mode
}

func launch(addr string, disabled bool) {
	if disabled {
		return
	}
	url := "http://" + addr + "/"
	if err := openBrowser(url); err != nil {
		log.Printf("Open %s manually (%v)", url, err)
		showLaunchError("无法自动打开浏览器，请手动访问 " + url)
	}
}
