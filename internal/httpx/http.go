package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Error struct {
	Code         int    `json:"-"`
	Message      string `json:"error"`
	SubmissionID string `json:"submission_id,omitempty"`
}

func (e Error) Error() string { return e.Message }

func PublicError(err error) Error {
	var failure Error
	if errors.As(err, &failure) {
		return failure
	}
	log.Print(err)
	return Error{Code: http.StatusInternalServerError, Message: "Internal server error"}
}

func Write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}

func Fail(w http.ResponseWriter, err error) {
	failure := PublicError(err)
	Write(w, failure.Code, failure)
}

func Reject(w http.ResponseWriter, status int, message string) {
	Write(w, status, Error{Code: status, Message: message})
}

type Client struct {
	baseURL string
	name    string
	http    *http.Client
}

func NewClient(baseURL, name string, timeout time.Duration) *Client {
	return &Client{baseURL: baseURL, name: name, http: &http.Client{Timeout: timeout}}
}

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (c *Client) Call(ctx context.Context, method, path, contentType string, body io.Reader) (Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return Response{}, err
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return Response{}, c.unavailable(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return Response{}, c.unavailable(err)
	}
	if response.StatusCode >= 400 {
		var failure Error
		if err := json.Unmarshal(data, &failure); err != nil || failure.Message == "" {
			failure.Message = fmt.Sprintf("%s: %s", c.name, response.Status)
		} else {
			failure.Message = c.name + ": " + failure.Message
		}
		failure.Code = response.StatusCode
		return Response{}, failure
	}
	return Response{Status: response.StatusCode, Header: response.Header, Body: data}, nil
}

func (c *Client) unavailable(err error) Error {
	log.Printf("%s: %v", c.name, err)
	return Error{Code: http.StatusServiceUnavailable, Message: c.name + " is unavailable"}
}

func Decode[T any](response Response) (T, error) {
	var value T
	if err := json.Unmarshal(response.Body, &value); err != nil {
		return value, Error{Code: http.StatusBadGateway, Message: "Invalid response from service"}
	}
	return value, nil
}