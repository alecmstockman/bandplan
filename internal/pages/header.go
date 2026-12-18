package pages

import (
	"bandplan/internal/models"
	"net/http"
	"net/url"
	"strings"
)

func HeaderData(r *http.Request, title string) models.PageHeaderData {
	return models.PageHeaderData{
		Title:   title,
		BackURL: InternalBackURL(r.URL.Query().Get("return"), "/"),
		HelpURL: "/help?" + url.Values{"return": {r.URL.RequestURI()}}.Encode(),
	}
}

func InternalBackURL(returnTo, fallback string) string {
	returnTo = strings.TrimSpace(returnTo)
	if returnTo == "" || strings.HasPrefix(returnTo, "//") {
		return fallback
	}

	parsed, err := url.ParseRequestURI(returnTo)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/") {
		return fallback
	}

	return returnTo
}
