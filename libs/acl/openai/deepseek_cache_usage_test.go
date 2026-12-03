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

package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudwego/eino/schema"
	openai "github.com/meguminnnnnnnnn/go-openai"
	"github.com/stretchr/testify/require"
)

func TestDeepSeekCacheUsageConversion(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want int
	}{
		{"extension only", `"prompt_cache_hit_tokens":48`, 48},
		{"standard wins", `"prompt_tokens_details":{"cached_tokens":64,"cache_write_tokens":8},"prompt_cache_hit_tokens":32`, 64},
		{"zero standard", `"prompt_tokens_details":{"cached_tokens":0,"cache_write_tokens":8},"prompt_cache_hit_tokens":32`, 32},
		{"negative", `"prompt_cache_hit_tokens":-1`, 0},
		{"malformed", `"prompt_cache_hit_tokens":"invalid"`, 0},
		{"fractional", `"prompt_cache_hit_tokens":1.5`, 0},
		{"null", `"prompt_cache_hit_tokens":null`, 0},
		{"overflow", `"prompt_cache_hit_tokens":99999999999999999999999`, 0},
		{"missing", `"unused":true`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var usage openai.Usage
			require.NoError(t, json.Unmarshal([]byte(`{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120,"completion_tokens_details":{"reasoning_tokens":5},`+tc.raw+"}"), &usage))
			got := toEinoTokenUsage(&usage)
			require.Equal(t, tc.want, got.PromptTokenDetails.CachedTokens)
			require.Equal(t, 100, got.PromptTokens)
			require.Equal(t, 20, got.CompletionTokens)
			require.Equal(t, 120, got.TotalTokens)
			require.Equal(t, 5, got.CompletionTokensDetails.ReasoningTokens)
			if usage.PromptTokensDetails != nil {
				require.Equal(t, 8, got.PromptTokenDetails.CacheWriteTokens)
			}
			cb := toModelCallbackUsage(&schema.ResponseMeta{Usage: got})
			require.Equal(t, tc.want, cb.PromptTokenDetails.CachedTokens)
		})
	}
	require.Nil(t, toEinoTokenUsage(nil))
}

func TestDeepSeekCacheUsageHTTP(t *testing.T) {
	const usage = `{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120,"prompt_cache_hit_tokens":48}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Stream bool }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: "+`{"id":"test","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"ok"},"finish_reason":null}]}`+"\n\n")
			fmt.Fprint(w, "data: "+`{"id":"test","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+"\n\n")
			fmt.Fprint(w, "data: "+`{"id":"test","object":"chat.completion.chunk","choices":[],"usage":`+usage+"}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":`+usage+"}")
	}))
	defer server.Close()
	ctx := context.Background()
	client, err := NewClient(ctx, &Config{BaseURL: server.URL, Model: "test", APIKey: "test", HTTPClient: server.Client()})
	require.NoError(t, err)
	input := []*schema.Message{schema.UserMessage("hello")}
	msg, err := client.Generate(ctx, input)
	require.NoError(t, err)
	stream, err := client.Stream(ctx, input)
	require.NoError(t, err)
	// ConcatMessageStream owns and closes the reader.
	joined, err := schema.ConcatMessageStream(stream)
	require.NoError(t, err)
	for _, result := range []*schema.Message{msg, joined} {
		require.Equal(t, "ok", result.Content)
		require.NotNil(t, result.ResponseMeta)
		require.NotNil(t, result.ResponseMeta.Usage)
		require.Equal(t, 48, result.ResponseMeta.Usage.PromptTokenDetails.CachedTokens)
		require.Equal(t, 120, result.ResponseMeta.Usage.TotalTokens)
	}
}
