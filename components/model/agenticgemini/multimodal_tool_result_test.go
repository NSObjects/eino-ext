/*
 * Copyright 2026 CloudWeGo Authors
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

package agenticgemini

import (
	"encoding/json"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestMultimodalFunctionToolResult(t *testing.T) {
	result := &schema.FunctionToolResult{
		Name: "inspect",
		CallID: "call-123",
		Content: []*schema.FunctionToolResultContentBlock{
			{Type: schema.FunctionToolResultContentBlockTypeText, Text: &schema.UserInputText{Text: `{"status":`}},
			{Type: schema.FunctionToolResultContentBlockTypeText, Text: &schema.UserInputText{Text: `"ok"}`}},
			{Type: schema.FunctionToolResultContentBlockTypeImage, Image: &schema.UserInputImage{Base64Data: "aGVsbG8=", MIMEType: "image/png"}},
			{Type: schema.FunctionToolResultContentBlockTypeAudio, Audio: &schema.UserInputAudio{Base64Data: "aGVsbG8=", MIMEType: "audio/wav"}},
			{Type: schema.FunctionToolResultContentBlockTypeVideo, Video: &schema.UserInputVideo{Base64Data: "aGVsbG8=", MIMEType: "video/mp4"}},
			{Type: schema.FunctionToolResultContentBlockTypeFile, File: &schema.UserInputFile{FileID: "gs://bucket/doc.pdf", MIMEType: "application/pdf"}},
		},
	}
	part, err := convFunctionToolResult(result)
	require.NoError(t, err)
	fr := part.FunctionResponse
	require.Equal(t, result.CallID, fr.ID)
	require.Equal(t, result.Name, fr.Name)
	require.Equal(t, "ok", fr.Response["status"])
	require.Len(t, fr.Parts, 4)
	for i, mime := range []string{"image/png", "audio/wav", "video/mp4"} {
		require.Equal(t, mime, fr.Parts[i].InlineData.MIMEType)
		require.Equal(t, []byte("hello"), fr.Parts[i].InlineData.Data)
	}
	require.Equal(t, "gs://bucket/doc.pdf", fr.Parts[3].FileData.FileURI)
	raw, err := json.Marshal(part)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"id":"call-123"`)
	require.Contains(t, string(raw), `"inlineData"`)
}

func TestFunctionToolResultTextCompatibility(t *testing.T) {
	for _, tc := range []struct {
		text string
		want map[string]any
	}{
		{`{"ok":true}`, map[string]any{"ok": true}},
		{"plain", map[string]any{"output": "plain"}},
		{"null", map[string]any{"output": "null"}},
		{"", map[string]any{"output": ""}},
	} {
		part, err := convFunctionToolResult(&schema.FunctionToolResult{
			Name: "test", CallID: "id",
			Content: []*schema.FunctionToolResultContentBlock{{Type: schema.FunctionToolResultContentBlockTypeText, Text: &schema.UserInputText{Text: tc.text}}},
		})
		require.NoError(t, err)
		require.Equal(t, tc.want, part.FunctionResponse.Response)
		require.Empty(t, part.FunctionResponse.Parts)
	}
}

func TestFunctionToolResultInvalidMedia(t *testing.T) {
	for _, block := range []*schema.FunctionToolResultContentBlock{
		nil,
		{Type: schema.FunctionToolResultContentBlockTypeText},
		{Type: schema.FunctionToolResultContentBlockTypeImage},
		{Type: schema.FunctionToolResultContentBlockTypeAudio},
		{Type: schema.FunctionToolResultContentBlockTypeVideo},
		{Type: schema.FunctionToolResultContentBlockTypeFile},
		{Type: schema.FunctionToolResultContentBlockTypeImage, Image: &schema.UserInputImage{Base64Data: "not-base64!", MIMEType: "image/png"}},
		{Type: schema.FunctionToolResultContentBlockTypeImage, Image: &schema.UserInputImage{Base64Data: "aGVsbG8="}},
		{Type: schema.FunctionToolResultContentBlockTypeImage, Image: &schema.UserInputImage{URL: "file:///tmp/test.png", MIMEType: "image/png"}},
		{Type: schema.FunctionToolResultContentBlockTypeImage, Image: &schema.UserInputImage{MIMEType: "image/png"}},
	} {
		_, err := convFunctionToolResult(&schema.FunctionToolResult{Content: []*schema.FunctionToolResultContentBlock{block}})
		require.Error(t, err)
	}
	_, err := convFunctionToolResult(nil)
	require.Error(t, err)
}
