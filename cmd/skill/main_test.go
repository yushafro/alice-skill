package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yushafro/alice-skill/internal/test"
)

type want struct {
	statusCode int
	response   string
}

func TestWebhook(t *testing.T) {
	tests := []test.Test[string, want]{
		{
			Name: http.MethodGet,
			Want: want{
				statusCode: http.StatusMethodNotAllowed,
				response:   "",
			},
			WantError: true,
		},
		{
			Name: http.MethodPost,
			Want: want{
				statusCode: http.StatusOK,
				response: `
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
			Name: http.MethodPut,
			Want: want{
				statusCode: http.StatusMethodNotAllowed,
				response:   "",
			},
			WantError: true,
		},
		{
			Name: http.MethodDelete,
			Want: want{
				statusCode: http.StatusMethodNotAllowed,
				response:   "",
			},
			WantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			req := httptest.NewRequest(tt.Name, "/", nil)
			w := httptest.NewRecorder()
			webhook(w, req)
			res := w.Result()

			require.Equal(t, tt.Want.statusCode, res.StatusCode)

			if !tt.WantError {
				require.JSONEq(t, tt.Want.response, w.Body.String())
			}
		})
	}
}
