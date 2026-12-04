/*
 * Copyright 2025 CloudWeGo Authors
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

package cozeloop

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go/spec/tracespec"
	"github.com/stretchr/testify/require"
)

func TestAgenticCallbackOnlyUsage(t *testing.T) {
	reader, writer := schema.Pipe[callbacks.CallbackOutput](3)
	defer reader.Close()
	first := &model.TokenUsage{
		PromptTokens: 100, CompletionTokens: 1, TotalTokens: 101,
		PromptTokenDetails: model.PromptTokenDetails{CachedTokens: 40},
	}
	writer.Send(&model.AgenticCallbackOutput{Message: &schema.AgenticMessage{Role: schema.AgenticRoleTypeAssistant}, TokenUsage: first}, nil)
	writer.Send(&model.AgenticCallbackOutput{TokenUsage: &model.TokenUsage{
		CompletionTokens: 20, TotalTokens: 120,
		CompletionTokensDetails: model.CompletionTokensDetails{ReasoningTokens: 5},
	}}, nil)
	writer.Close()
	got := (defaultDataParser{}).ParseAgenticModelStreamOutput(context.Background(), reader)
	require.Equal(t, 100, got[tracespec.InputTokens])
	require.Equal(t, 40, got[tracespec.InputCachedTokens])
	require.Equal(t, 20, got[tracespec.OutputTokens])
	require.Equal(t, 5, got[tracespec.ReasoningTokens])
	require.Equal(t, 120, got[tracespec.Tokens])
	require.Equal(t, 1, first.CompletionTokens)
}

func TestCallbackUsageMessagePrecedence(t *testing.T) {
	reader, writer := schema.Pipe[callbacks.CallbackOutput](2)
	defer reader.Close()
	writer.Send(&model.CallbackOutput{
		Message: &schema.Message{Role: schema.Assistant, Content: "ok", ResponseMeta: &schema.ResponseMeta{
			Usage: &schema.TokenUsage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12},
		}},
		TokenUsage: &model.TokenUsage{PromptTokens: 100, CompletionTokens: 200, TotalTokens: 300},
	}, nil)
	writer.Close()
	got := (defaultDataParser{}).ParseChatModelStreamOutput(context.Background(), reader)
	require.Equal(t, 10, got[tracespec.InputTokens])
	require.Equal(t, 2, got[tracespec.OutputTokens])
	require.Equal(t, 12, got[tracespec.Tokens])
}

func TestMergeCallbackUsageSnapshots(t *testing.T) {
	require.Nil(t, mergeCallbackUsage(nil, nil))
	first := &model.TokenUsage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15}
	got := mergeCallbackUsage(nil, first)
	require.NotSame(t, first, got)
	got = mergeCallbackUsage(got, &model.TokenUsage{PromptTokens: 10, CompletionTokens: 3, TotalTokens: 13})
	require.Equal(t, 10, got.PromptTokens)
	require.Equal(t, 3, got.CompletionTokens)
	require.Equal(t, 13, got.TotalTokens)
	require.Equal(t, 5, first.CompletionTokens)
}
