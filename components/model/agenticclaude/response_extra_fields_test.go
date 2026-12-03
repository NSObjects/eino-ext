/*
 * Copyright 2026 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package agenticclaude

import (
	"encoding/json"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/packages/respjson"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func TestResponseExtraFieldsIsolation(t *testing.T) {
	msg := &schema.AgenticMessage{Extra: map[string]any{keyOfCacheCreationInputTokens: 8, "caller": "untouched"}}
	fields := map[string]respjson.Field{
		keyOfCacheCreationInputTokens: respjson.NewField("99"),
		"trace_id": respjson.NewField(`"trace"`),
		"nullable": respjson.NewField("null"),
	}
	extractResponseExtraFields(msg, fields, nil)
	if GetResponseExtraFields(msg) != nil {
		t.Fatal("default should not capture fields")
	}
	extractResponseExtraFields(msg, fields, map[string]struct{}{})
	got := GetResponseExtraFields(msg)
	if len(got) != 3 || got["trace_id"] != `"trace"` || got["nullable"] != "null" {
		t.Fatalf("unexpected extra fields: %v", got)
	}
	if n, ok := GetCacheCreationInputTokens(msg); !ok || n != 8 {
		t.Fatal("provider extra overwrote cache statistics")
	}
	raw, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var restored schema.AgenticMessage
	if err = json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if GetResponseExtraFields(&restored)["trace_id"] != `"trace"` {
		t.Fatal("JSON round trip lost trace ID")
	}
}

func TestResponseExtraFieldsStream(t *testing.T) {
	converter := newStreamConverter()
	opts := model.GetImplSpecificOptions(&claudeOptions{}, WithResponseExtraFields("trace_id", "nested"))
	converter.responseExtraFieldKeys = opts.responseExtraFieldKeys
	var chunks []*schema.AgenticMessage
	for _, raw := range []string{
		`{"type":"message_start","trace_id":"start","message":{"id":"msg_test","type":"message","role":"assistant","model":"test","content":[],"usage":{"input_tokens":10,"output_tokens":0},"nested":{"a":1}}}`,
		`{"type":"message_delta","trace_id":"end","ignored":42,"delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":2}}`,
	} {
		var event anthropic.MessageStreamEventUnion
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		chunk, err := converter.toMessageStreamingChunk(event)
		if err != nil || chunk == nil {
			t.Fatalf("convert event: %v", err)
		}
		chunks = append(chunks, chunk)
	}
	joined, err := schema.ConcatAgenticMessages(chunks)
	if err != nil {
		t.Fatal(err)
	}
	got := GetResponseExtraFields(joined)
	if len(got) != 2 || got["trace_id"] != `"end"` || got["nested"] != `{"a":1}` {
		t.Fatalf("unexpected merged extra fields: %v", got)
	}
}
