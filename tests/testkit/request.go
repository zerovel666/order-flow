package testkit

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	userdto "order-flow/internal/modules/user/infrastructure/dto"
)

type request struct {
	Bearer      string
	Method      string
	Path        string
	AcceptType  string
	ContentType string
	Body        any
}

type Option func(*request)

func Bearer(token string) Option {
	return func(r *request) { r.Bearer = "Bearer " + token }
}

func As(user *userdto.User) Option {
	return Bearer(user.APIKeyHash)
}

func Body(body any) Option {
	return func(r *request) { r.Body = body }
}

func AcceptType(acceptType string) Option {
	return func(r *request) { r.AcceptType = acceptType }
}

func ContentType(contentType string) Option {
	return func(r *request) { r.ContentType = contentType }
}

func (kit *Kit) Get(path string, opts ...Option) (*http.Response, error) {
	return kit.Do(http.MethodGet, path, opts...)
}

func (kit *Kit) Post(path string, body any, opts ...Option) (*http.Response, error) {
	return kit.Do(http.MethodPost, path, append([]Option{Body(body)}, opts...)...)
}

func (kit *Kit) Delete(path string, body any, opts ...Option) (*http.Response, error) {
	return kit.Do(http.MethodDelete, path, append([]Option{Body(body)}, opts...)...)
}

func (kit *Kit) Do(method string, path string, opts ...Option) (*http.Response, error) {
	r := &request{
		Method:      method,
		Path:        kit.BaseURL + path,
		AcceptType:  "application/json",
		ContentType: "application/json",
	}

	for _, opt := range opts {
		opt(r)
	}

	body, err := encodeBody(r.Body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(
		kit.ctx,
		r.Method,
		r.Path,
		body,
	)
	if err != nil {
		return nil, err
	}

	if r.Bearer != "" {
		req.Header.Set("Authorization", r.Bearer)
	}
	if r.AcceptType != "" {
		req.Header.Set("Accept", r.AcceptType)
	}
	if body != nil && r.ContentType != "" {
		req.Header.Set("Content-Type", r.ContentType)
	}

	return kit.Client.Do(req)
}

func encodeBody(body any) (io.Reader, error) {
	switch b := body.(type) {
	case nil:
		return nil, nil
	case io.Reader:
		return b, nil
	case []byte:
		return bytes.NewReader(b), nil
	case string:
		return bytes.NewReader([]byte(b)), nil
	default:
		data, err := json.Marshal(b)
		if err != nil {
			return nil, err
		}

		return bytes.NewReader(data), nil
	}
}
