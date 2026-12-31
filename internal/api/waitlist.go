package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Signup is a request to join the beta waitlist.
type Signup struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Note      string `json:"note,omitempty"`
	Source    string `json:"source,omitempty"`
}

// JoinWaitlist calls POST /v1/waitlist, which takes no API key. A signup the
// server refuses is an Error with code invalid_signup and a message for each
// field in Fields.
func (c *Client) JoinWaitlist(ctx context.Context, s Signup) error {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	_, data, err := c.do(ctx, http.MethodPost, c.Host+"/v1/waitlist", body, h)
	if err != nil {
		return err
	}
	// A 200 from something else, such as a proxy's sign-in page, saved nothing.
	var r struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return fmt.Errorf("unexpected /v1/waitlist response: %w", err)
	}
	if r.Status != "joined" {
		return errors.New("unexpected /v1/waitlist response: it doesn't say you joined")
	}
	return nil
}
