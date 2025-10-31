package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
)

type JellyfinSearchRequestOptions struct {
	Authorization string
	LegacyToken   *string
	UserId        *string
	Query         url.Values
}

type JellyfinRequestOptions struct {
	Authorization string
	LegacyToken   *string
	Path          string
	Query         url.Values
}

func (c *ServicesContext) JellyfinSearchRequest(options JellyfinSearchRequestOptions) map[string]interface{} {
	var url string

	if options.UserId == nil {
		url = fmt.Sprintf("%s/Items?%s", c.JellyfinUrl, options.Query.Encode())
	} else {
		url = fmt.Sprintf("%s/Users/%s/Items?%s", c.JellyfinUrl, *options.UserId, options.Query.Encode())
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	req.Header.Add("Authorization", options.Authorization)

	if options.LegacyToken != nil {
		req.Header.Add("X-Mediabrowser-Toekn", *options.LegacyToken)
	}

	client := &http.Client{}

	res, err := client.Do(req)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 300 {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	return data
}

func (c *ServicesContext) JellyfinRequest(options JellyfinRequestOptions) interface{} {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s%s?%s", c.JellyfinUrl, options.Path, options.Query.Encode()), nil)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	req.Header.Add("Authorization", options.Authorization)

	if options.LegacyToken != nil {
		req.Header.Add("X-Mediabrowser-Toekn", *options.LegacyToken)
	}

	client := &http.Client{}

	res, err := client.Do(req)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 300 {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		slog.Error(fmt.Sprintf("%s", err))
		return nil
	}

	return data
}

func MakeQueryString(params map[string]interface{}) string {
	queryParams := url.Values{}

	for key, value := range params {
		switch v := value.(type) {
		case string:
			queryParams.Add(key, v)
		case int:
			queryParams.Add(key, strconv.Itoa(v))
		case bool:
			queryParams.Add(key, strconv.FormatBool(v))
		case []string:
			for _, item := range v {
				queryParams.Add(key, item)
			}
		default:
			queryParams.Add(key, fmt.Sprintf("%v", v))
		}
	}

	return fmt.Sprintf("?%s", queryParams.Encode())
}
