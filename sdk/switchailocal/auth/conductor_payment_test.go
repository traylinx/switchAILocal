// Copyright 2026 The switchAILocal Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package auth

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// A wallet that was empty is asked again a minute later: whoever has just paid must not wait half an hour.
func TestMarkResult_PaymentRequiredIsAskedAgainAfterAMinute(t *testing.T) {
	for _, model := range []string{"some-model", ""} {
		m := NewManager(nil, nil, nil)
		if _, err := m.Register(context.Background(), &Auth{ID: "wallet", Provider: "some-provider"}); err != nil {
			t.Fatal(err)
		}
		m.MarkResult(context.Background(), Result{
			AuthID: "wallet", Provider: "some-provider", Model: model,
			Error: &Error{HTTPStatus: http.StatusPaymentRequired, Message: "Insufficient credits"},
		})
		auth, ok := m.GetByID("wallet")
		if !ok {
			t.Fatal("auth is gone")
		}
		now := time.Now()
		if blocked, _, _ := isAuthBlockedForModel(auth, model, now); !blocked {
			t.Errorf("model %q: asked again at once", model)
		}
		if blocked, _, next := isAuthBlockedForModel(auth, model, now.Add(time.Minute+time.Second)); blocked {
			t.Errorf("model %q: still blocked after a minute, until %s", model, next)
		}
	}
}
