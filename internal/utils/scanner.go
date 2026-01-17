package utils

import (
	"crypto/tls"
	"net/http"
	"time"
)

// CheckRedirectChain returns the number of redirects and the final destination URL
func CheckRedirectChain(targetURL string) (int, string, error) {
	redirects := 0
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			redirects++
			if redirects > 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	resp, err := client.Get(targetURL)
	if err != nil {
		return redirects, targetURL, err
	}
	defer resp.Body.Close()

	return redirects, resp.Request.URL.String(), nil
}
