package main

import "net/http"

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	return http.ListenAndServe(":3000", http.HandlerFunc(webhook))
}

func webhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)

		return
	}

	w.Header().Add("Content-Type", "application/json")

	w.Write([]byte(`
			{
        "response": {
          "text": "Извините, я пока ничего не умею"
        },
        "version": "1.0"
      }
	`))
}
