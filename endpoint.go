//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package web

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
)

// EndpointHandler provides utility functions for implementing a
// service endpoint.
type EndpointHandler struct {
	Logger *slog.Logger
}

// SendApplicationJSONResponse sends the given content as a JSON response to the client.
func (h *EndpointHandler) SendApplicationJSONResponse(w http.ResponseWriter, r *http.Request, status int, content any) {
	h.Logger.Debug("sending 'application/json' response", slog.String("path", r.URL.Path), slog.String("method", r.Method), slog.Int("status", status))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(content)
	if err != nil {
		h.Logger.Error("failed to send 'application/json' response", slog.String("path", r.URL.Path), slog.String("method", r.Method), slog.Any("err", err))
	}
}

// SendPlainTextResponse sends the given content as a plain text response to the client.
func (h *EndpointHandler) SendPlainTextResponse(w http.ResponseWriter, r *http.Request, status int, content string) {
	h.Logger.Debug("sending 'text/plain' response", slog.String("path", r.URL.Path), slog.String("method", r.Method), slog.Int("status", status))
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(status)
	_, err := w.Write([]byte(content))
	if err != nil {
		h.Logger.Error("failed to send 'text/plain' response", slog.String("path", r.URL.Path), slog.String("method", r.Method), slog.Any("err", err))
	}
}

// SendNotFound sends a [http.StatusNotFound] to the client.
func (h *EndpointHandler) SendNotFound(w http.ResponseWriter, r *http.Request) {
	h.Logger.Info("sending 'not found' status", slog.String("path", r.URL.Path), slog.String("method", r.Method))
	http.NotFound(w, r)
}

// SendError sends the given status as an error response to the client.
func (h *EndpointHandler) SendError(w http.ResponseWriter, r *http.Request, status int, cause error) {
	h.Logger.Warn("sending 'error' status", slog.String("path", r.URL.Path), slog.String("method", r.Method), slog.Int("status", status), slog.Any("err", cause))
	http.Error(w, http.StatusText(status), status)
}

// QueryParam defines a query parameter to be decoded from a HTTP request.
type QueryParam struct {
	// Key defines the name of the parameter to decode.
	Key string
	// Default defines the [DecodedQueryParam] to return, in case the parameter is
	// not set. If Default is set to nil, the parameter is considered mandatory and
	// decode [DecodeQueryParams] will fail, if the parameter is missing.
	Default DecodedQueryParam
	// Decoder defines the decoder function to use for parameter decoding.
	Decoder QueryParamDecoderFunc
}

// QueryParamDecoderFunc defines a decoder function for a query parameter.
type QueryParamDecoderFunc func(key, value string) (DecodedQueryParam, error)

// DecodedQueryParam interface provides access to a decoded query parameter.
type DecodedQueryParam interface {
	// ParamKey gets the query parameter name.
	ParamKey() string
	// ParamValue gets the query parmaeter value.
	ParamValue() any
}

// DecodeQueryParams decodes the given query parameters from the given HTTP request.
func DecodeQueryParams(r *http.Request, params ...QueryParam) ([]DecodedQueryParam, error) {
	query := r.URL.Query()
	decoded := make([]DecodedQueryParam, 0, len(query))
	for _, param := range params {
		values := query[param.Key]
		if len(values) > 0 {
			for _, value := range values {
				decodedValue, err := param.Decoder(param.Key, value)
				if err != nil {
					return nil, err
				}
				decoded = append(decoded, decodedValue)
			}
		} else if param.Decoder != nil {
			decoded = append(decoded, param.Default)
		} else {
			return nil, fmt.Errorf("missing mandatory param: '%s' in '%s %s'", param.Key, r.Method, r.URL.Path)
		}
	}
	return decoded, nil
}

// NewDecodedQueryParam creates [DecodedQueryParam] instance using the given
// key/value pair.
func NewDecodedQueryParam[T any](key string, value T) DecodedQueryParam {
	return &decodedQueryParam[T]{
		Key:   key,
		Value: value,
	}
}

type decodedQueryParam[T any] struct {
	Key   string
	Value T
}

func (p *decodedQueryParam[T]) ParamKey() string {
	return p.Key
}

func (p *decodedQueryParam[T]) ParamValue() any {
	return p.Value
}

// DecodeString decodes a string query parameter.
func DecodeString(key, value string) (DecodedQueryParam, error) {
	return NewDecodedQueryParam(key, value), nil
}

// DecodeBool decodes a bool query parameter.
func DecodeBool(key, value string) (DecodedQueryParam, error) {
	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return nil, fmt.Errorf("failed to decode bool parameter: '%s'= %q (cause: %w)", key, value, err)
	}
	return NewDecodedQueryParam(key, boolValue), nil
}

// TypedQueryParam casts a query parameter value to the given type.
func TypedQueryParam[T any](param DecodedQueryParam) (T, error) {
	value, ok := param.ParamValue().(T)
	var none T
	if !ok {
		return none, fmt.Errorf("unexpected parameter type '%s' for param '%s'", reflect.TypeFor[T]().String(), param.ParamKey())
	}
	return value, nil
}
