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
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestAgenticStreamInterleavedToolCallsWire(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, delta := range []string{
			`{"role":"assistant","content":"before"}`,
			`{"tool_calls":[{"index":0,"id":"a","type":"function","function":{"name":"first","arguments":"{\"x\":"}},{"index":1,"id":"b","type":"function","function":{"name":"second","arguments":"{\"y\":"}}]}`,
			`{"content":"between"}`,
			`{"tool_calls":[{"index":1,"function":{"arguments":"2}"}},{"index":0,"function":{"arguments":"1}"}}]}`,
			`{"content":"after"}`,
		} {
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":%s}]}\n\n", delta)
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := NewAgenticClient(ctx, &Config{BaseURL: server.URL, APIKey: "test", Model: "test"})
	require.NoError(t, err)
	stream, err := client.Stream(ctx, []*schema.AgenticMessage{{
		Role: schema.AgenticRoleTypeUser,
		ContentBlocks: []*schema.ContentBlock{schema.NewContentBlock(&schema.UserInputText{Text: "question"})},
	}})
	require.NoError(t, err)
	defer stream.Close()

	var frames []*schema.AgenticMessage
	var indices []int
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		require.NotNil(t, msg)
		frames = append(frames, msg)
		for _, block := range msg.ContentBlocks {
			require.NotNil(t, block.StreamingMeta)
			indices = append(indices, block.StreamingMeta.Index)
		}
	}
	require.Equal(t, []int{0, 1, 2, 3, 2, 1, 4}, indices)
	msg, err := schema.ConcatAgenticMessages(frames)
	require.NoError(t, err)
	require.Len(t, msg.ContentBlocks, 5)
	require.Equal(t, "before", msg.ContentBlocks[0].AssistantGenText.Text)
	require.Equal(t, "a", msg.ContentBlocks[1].FunctionToolCall.CallID)
	require.Equal(t, "first", msg.ContentBlocks[1].FunctionToolCall.Name)
	require.Equal(t, `{"x":1}`, msg.ContentBlocks[1].FunctionToolCall.Arguments)
	require.Equal(t, "b", msg.ContentBlocks[2].FunctionToolCall.CallID)
	require.Equal(t, "second", msg.ContentBlocks[2].FunctionToolCall.Name)
	require.Equal(t, `{"y":2}`, msg.ContentBlocks[2].FunctionToolCall.Arguments)
	require.Equal(t, "between", msg.ContentBlocks[3].AssistantGenText.Text)
	require.Equal(t, "after", msg.ContentBlocks[4].AssistantGenText.Text)
}
