package bark

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSendEventIsolation(t *testing.T) {
	var mu sync.Mutex
	var received []Core
	server := httptest.NewServer(http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		var event Core
		if err := json.NewDecoder(req.Body).Decode(&event); err != nil {
			http.Error(resp, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		received = append(received, event)
		mu.Unlock()
	}))
	defer server.Close()

	client, err := NewBark(server.URL, "device", server.Client())
	require.NoError(t, err)
	client.Group = "shared"
	client.Title = "default"
	client.Body = "default body"
	first := Core{Title: "first", Body: "one", URL: "https://example.org", Copy: "value", Group: "private"}
	require.NoError(t, client.SendEvent(first))
	require.NoError(t, client.SendEvent(Core{}))

	want := []Core{first, {Title: "default", Body: "default body", Group: "shared"}}
	var senders sync.WaitGroup
	for index := range 8 {
		title := fmt.Sprintf("event-%d", index)
		event := Core{Title: title, Body: title, Group: "shared"}
		want = append(want, event)
		senders.Go(func() {
			if err := client.SendEvent(event); err != nil {
				t.Error(err)
			}
		})
	}
	senders.Wait()

	mu.Lock()
	defer mu.Unlock()
	require.ElementsMatch(t, want, received)
	require.Equal(t, "default", client.Title)
	require.Empty(t, client.URL)
	require.Empty(t, client.Copy)
}
