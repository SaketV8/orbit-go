package utils

import "net/url"

// if utils.UrlAreEqual(backend.Url, b.Url) {
// if backend.Url.String() == b.Url.String() {
//
// just here for the lesson learned :)
func UrlAreEqual(url_1 *url.URL, url_2 *url.URL) bool {
	if url_1.Scheme == url_2.Scheme && url_1.Host == url_2.Host && url_1.Path == url_2.Path {
		return true
	}

	return false
}
