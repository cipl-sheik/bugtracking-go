//nolint:all // Don't lint example code.
package bugtrackhttp_test

import (
	"net/http"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackhttp "github.com/cipl-sheik/bugtracking-go/http"
)

// For a longer and executable example, see
// https://github.com/cipl-sheik/bugtracking-go/tree/master/_examples/http.
func Example() {
	// Initialize the BugTrack SDK once in the main function.
	// bugtrack.Init(...)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Capture with the request context so the request-specific scope and
		// trace are applied to the event.
		_, err := http.Get("example.com")
		if err != nil {
			bugtrack.CaptureError(r.Context(), err)
		}
	})

	// Wrap the default mux with BugTrack to capture panics and report errors.
	//
	// Alternatively, you can also wrap individual handlers if you need to use
	// different options for different parts of your app.
	handler := bugtrackhttp.New(bugtrackhttp.Options{}).Handle(http.DefaultServeMux)

	server := http.Server{
		Addr:              ":0",
		ReadHeaderTimeout: 3 * time.Second,
		Handler:           handler,
	}
	server.ListenAndServe()
}
