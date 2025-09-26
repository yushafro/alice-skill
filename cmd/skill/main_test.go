package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
	"github.com/yushafro/alice-skill/pkg/test"
)

type want struct {
	statusCode int
	response   string
}

type (
	request  test.Request[string]
	response test.Response[string]
)

func TestWebhook(t *testing.T) {
	t.Parallel()

	tests := []test.Test[request, response]{
		{
			Name: "method GET is not allowed",
			Args: request{
				Method: http.MethodGet,
			},
			Want: response{
				StatusCode: http.StatusMethodNotAllowed,
				Response:   "",
			},
		},
		{
			Name: "valid request",
			Args: request{
				Method: http.MethodPost,
			},
			Want: response{
				StatusCode: http.StatusOK,
				Response: `
					{
						"response": {
							"text": "Извините, я пока ничего не умею"
						},
						"version": "1.0"
					}
				`,
			},
		},
		{
			Name: "method PUT is not allowed",
			Args: request{
				Method: http.MethodPut,
			},
			Want: response{
				StatusCode: http.StatusMethodNotAllowed,
				Response:   "",
			},
		},
		{
			Name: "method DELETE is not allowed",
			Args: request{
				Method: http.MethodDelete,
			},
			Want: response{
				StatusCode: http.StatusMethodNotAllowed,
				Response:   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			handler := http.HandlerFunc(webhook)
			server := httptest.NewServer(handler)
			defer server.Close()

			client := req.C()
			request := client.R()
			res, err := request.Send(tt.Args.Method, server.URL)

			require.NoError(t, err)
			require.Equal(t, tt.Want.StatusCode, res.StatusCode)

			if res.IsSuccessState() {
				require.JSONEq(t, tt.Want.Response, res.String())
			}
		})
	}
}
