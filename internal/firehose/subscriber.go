package firehose

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/bluesky-social/indigo/atproto/syntax"
)

// EventType identifies the kind of firehose event.
type EventType string

const (
	EventTypeIdentity   EventType = "identity"
	EventTypeAccount    EventType = "account"
	EventTypeCommit     EventType = "commit"
	EventTypeSync       EventType = "sync"
)

// Event represents a filtered firehose event relevant to identity exploration.
type Event struct {
	Type      EventType       `json:"type"`
	Seq       int64           `json:"seq"`
	DID       string          `json:"did"`
	Time      string          `json:"time"`
	Detail    string          `json:"detail,omitempty"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// Subscriber connects to a relay firehose and filters for identity-related events.
type Subscriber struct {
	relayURL string
	client   *http.Client
	mu       sync.Mutex
	running  bool
	cancel   context.CancelFunc
}

// NewSubscriber creates a new firehose subscriber.
func NewSubscriber(relayURL string) *Subscriber {
	if relayURL == "" {
		relayURL = "https://bsky.network"
	}
	return &Subscriber{
		relayURL: relayURL,
		client:   &http.Client{},
	}
}

// Subscribe starts listening to the firehose and returns a channel of events.
// The subscriber filters for identity-related events only.
func (s *Subscriber) Subscribe(ctx context.Context) (<-chan Event, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil, fmt.Errorf("already running")
	}
	s.running = true
	s.mu.Unlock()

	url := fmt.Sprintf("%s/xrpc/com.atproto.sync.subscribeRepos", s.relayURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connecting to relay: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("relay returned status %d", resp.StatusCode)
	}

	ch := make(chan Event, 100)
	ctx, s.cancel = context.WithCancel(ctx)

	go func() {
		defer close(ch)
		defer resp.Body.Close()
		defer func() {
			s.mu.Lock()
			s.running = false
			s.mu.Unlock()
		}()

		decoder := json.NewDecoder(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			var raw json.RawMessage
			if err := decoder.Decode(&raw); err != nil {
				if err == io.EOF || ctx.Err() != nil {
					return
				}
				// Skip malformed frames
				continue
			}

			// Parse the event to check if it's identity-related
			var header struct {
				Type string `json:"type"`
				Seq  int64  `json:"seq"`
			}
			if err := json.Unmarshal(raw, &header); err != nil {
				continue
			}

			did := ""
			detail := ""
			var evtType EventType

			switch header.Type {
			case "#identity":
				evtType = EventTypeIdentity
				var body struct {
					Did   string `json:"did"`
					Seq   int64  `json:"seq"`
					Time  string `json:"time"`
					Handle string `json:"handle,omitempty"`
				}
				if err := json.Unmarshal(raw, &body); err == nil {
					did = body.Did
					detail = fmt.Sprintf("handle=%s", body.Handle)
				}
			case "#account":
				evtType = EventTypeAccount
				var body struct {
					Did   string `json:"did"`
					Seq   int64  `json:"seq"`
					Time  string `json:"time"`
					Status string `json:"status,omitempty"`
				}
				if err := json.Unmarshal(raw, &body); err == nil {
					did = body.Did
					detail = fmt.Sprintf("status=%s", body.Status)
				}
			case "#commit":
				// Only include commits if they involve identity-related collections
				var body struct {
					Did  string `json:"repo"`
					Seq  int64  `json:"seq"`
					Time string `json:"time"`
					Ops  []struct {
						Path string `json:"path"`
						Action string `json:"action"`
					} `json:"ops"`
				}
				if err := json.Unmarshal(raw, &body); err == nil {
					did = body.Did
					for _, op := range body.Ops {
						if isIdentityCollection(op.Path) {
							detail = op.Path
							evtType = EventTypeCommit
							break
						}
					}
				}
				if evtType == "" {
					continue
				}
			default:
				continue
			}

			if evtType == "" {
				continue
			}

			// Validate DID
			if did != "" {
				if _, err := syntax.ParseDID(did); err != nil {
					continue
				}
			}

			select {
			case ch <- Event{
				Type:   evtType,
				Seq:    header.Seq,
				DID:    did,
				Time:   "", // populated from body if available
				Detail: detail,
				Raw:    raw,
			}:
			case <-ctx.Done():
				return
			}
		}
	}()

	return ch, nil
}

// Stop cancels the subscription.
func (s *Subscriber) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func isIdentityCollection(path string) bool {
	identityCollections := []string{
		"app.bsky.actor.profile",
		"app.bsky.actor.status",
	}
	for _, col := range identityCollections {
		if len(path) >= len(col) && path[:len(col)] == col {
			return true
		}
	}
	return false
}
