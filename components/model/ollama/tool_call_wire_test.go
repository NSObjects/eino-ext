/*
 * Copyright 2024 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestNativeToolCallIDsWire(t *testing.T) {
	for _, streaming := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%v", streaming), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Stream *bool `json:"stream"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if body.Stream == nil || *body.Stream != streaming || r.URL.Path != "/api/chat" {
					t.Errorf("unexpected request: path=%s stream=%v", r.URL.Path, body.Stream)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if streaming {
					w.Header().Set("Content-Type", "application/x-ndjson")
					_, _ = fmt.Fprintln(w, `{"model":"test","message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"lookup","arguments":{"x":1}}}]},"done":false}`)
					_, _ = fmt.Fprintln(w, `{"model":"test","message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"lookup","arguments":{"x":2}}}]},"done":false}`)
					_, _ = fmt.Fprintln(w, `{"model":"test","message":{"role":"assistant","content":""},"done":true,"done_reason":"stop"}`)
				} else {
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprintln(w, `{"model":"test","message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"lookup","arguments":{"x":1}}},{"function":{"name":"lookup","arguments":{"x":2}}}]},"done":true,"done_reason":"stop"}`)
				}
			}))
			defer server.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cm, err := NewChatModel(ctx, &ChatModelConfig{
				BaseURL: server.URL, Model: "test", HTTPClient: server.Client(),
			})
			require.NoError(t, err)
			input := []*schema.Message{schema.UserMessage("lookup")}
			var msg *schema.Message
			if streaming {
				stream, err := cm.Stream(ctx, input)
				require.NoError(t, err)
				defer stream.Close()
				var chunks []*schema.Message
				for {
					chunk, err := stream.Recv()
					if err == io.EOF {
						break
					}
					require.NoError(t, err)
					chunks = append(chunks, chunk)
				}
				msg, err = schema.ConcatMessages(chunks)
				require.NoError(t, err)
			} else {
				msg, err = cm.Generate(ctx, input)
				require.NoError(t, err)
			}
			require.NotNil(t, msg)
			require.Len(t, msg.ToolCalls, 2)
			require.NotEqual(t, msg.ToolCalls[0].ID, msg.ToolCalls[1].ID)
			for i, call := range msg.ToolCalls {
				require.NotEmpty(t, call.ID)
				require.Nil(t, call.Index)
				require.Equal(t, "lookup", call.Function.Name)
				require.JSONEq(t, fmt.Sprintf(`{"x":%d}`, i+1), call.Function.Arguments)
			}
		})
	}
}
