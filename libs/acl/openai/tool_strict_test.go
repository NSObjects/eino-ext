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
	"sync"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestPerToolStrictModeRequest(t *testing.T) {
	ctx := context.Background()
	client, err := NewClient(ctx, &Config{Model: "test", APIKey: "test"})
	require.NoError(t, err)
	tools := []*schema.ToolInfo{{Name: "search"}, {Name: "weather"}, {Name: "other"}}
	bound, err := client.WithToolsForClient(tools)
	require.NoError(t, err)
	input := []*schema.Message{schema.UserMessage("hello")}
	strict := map[string]bool{"search": true, "weather": false}
	opt := WithToolStrictMode(strict)
	strict["search"] = false // option owns a snapshot
	for _, tc := range []struct {
		name string
		opts []model.Option
		want []string
	}{
		{"default", nil, nil},
		{"per-tool", []model.Option{opt}, []string{"search"}},
		{"replace", []model.Option{opt, WithToolStrictMode(map[string]bool{"weather": true})}, []string{"weather"}},
		{"clear", []model.Option{opt, WithToolStrictMode(nil)}, nil},
		{"dynamic tools", []model.Option{model.WithTools([]*schema.ToolInfo{{Name: "weather"}}), WithToolStrictMode(map[string]bool{"weather": true})}, []string{"weather"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, _, _, _, err := bound.genRequest(ctx, input, tc.opts...)
			require.NoError(t, err)
			raw, err := json.Marshal(req)
			require.NoError(t, err)
			var wire struct {
				Tools []struct {
					Function struct {
						Name string `json:"name"`
						Strict *bool `json:"strict"`
					} `json:"function"`
				} `json:"tools"`
			}
			require.NoError(t, json.Unmarshal(raw, &wire))
			var enabled []string
			for _, tool := range wire.Tools {
				if tool.Function.Strict != nil {
					require.True(t, *tool.Function.Strict)
					enabled = append(enabled, tool.Function.Name)
				}
			}
			require.Equal(t, tc.want, enabled)
		})
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			enable := i%2 == 0
			req, _, _, _, err := bound.genRequest(ctx, input, WithToolStrictMode(map[string]bool{"search": enable}))
			if err != nil {
				t.Error(err)
				return
			}
			if req.Tools[0].Function.Strict != enable || req.Tools[1].Function.Strict {
				t.Errorf("strict configuration leaked across requests")
			}
		}(i)
	}
	wg.Wait()
}
