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
	"sync"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestAgenticToolChoiceOptionsIsolation(t *testing.T) {
	client := &AgenticClient{}
	backing := []model.Option{
		model.WithAgenticToolChoice(&schema.AgenticToolChoice{Type: schema.ToolChoiceForced}),
		model.WithToolChoice(schema.ToolChoiceAllowed),
	}
	opts := backing[:1]
	converted := client.convertAgenticToolChoiceOpts(opts)
	require.Len(t, converted, 2)
	require.Equal(t, schema.ToolChoiceForced, *model.GetCommonOptions(nil, converted...).ToolChoice)
	original := model.GetCommonOptions(nil, backing[1])
	require.NotNil(t, original.ToolChoice)
	require.Equal(t, schema.ToolChoiceAllowed, *original.ToolChoice)
	require.Len(t, opts, 1)
}

func TestAgenticToolChoiceOptionsConcurrentReuse(t *testing.T) {
	client := &AgenticClient{}
	backing := []model.Option{
		model.WithAgenticToolChoice(&schema.AgenticToolChoice{Type: schema.ToolChoiceForced}),
		model.WithToolChoice(schema.ToolChoiceAllowed),
	}
	opts := backing[:1]
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			converted := client.convertAgenticToolChoiceOpts(opts)
			choice := model.GetCommonOptions(nil, converted...).ToolChoice
			if choice == nil || *choice != schema.ToolChoiceForced {
				t.Error("derived tool choice was lost")
			}
			original := model.GetCommonOptions(nil, backing[1]).ToolChoice
			if original == nil || *original != schema.ToolChoiceAllowed {
				t.Error("caller-owned option was overwritten")
			}
		}()
	}
	wg.Wait()
}

func TestAgenticToolChoiceOptionsNoConversion(t *testing.T) {
	client := &AgenticClient{}
	require.Nil(t, client.convertAgenticToolChoiceOpts(nil))
	opts := []model.Option{model.WithToolChoice(schema.ToolChoiceAllowed)}
	converted := client.convertAgenticToolChoiceOpts(opts)
	require.Len(t, converted, 1)
	require.Equal(t, schema.ToolChoiceAllowed, *model.GetCommonOptions(nil, converted...).ToolChoice)
}
