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
	"encoding/json"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/require"
)

func TestChatCompletionFileInputWire(t *testing.T) {
	data := "aGVsbG8="
	msgs, err := agenticMessagesToMessages([]*schema.AgenticMessage{{
		Role: schema.AgenticRoleTypeUser,
		ContentBlocks: []*schema.ContentBlock{
			schema.NewContentBlock(&schema.UserInputText{Text: "read"}),
			schema.NewContentBlock(&schema.UserInputFile{Base64Data: data, MIMEType: "application/pdf", Name: "report.pdf"}),
		},
	}})
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	msg, err := buildMessageFromUserInputMultiContent(msgs[0])
	require.NoError(t, err)
	raw, err := json.Marshal(msg)
	require.NoError(t, err)
	require.JSONEq(t, `{"role":"user","content":[{"type":"text","text":"read"},{"type":"file","file":{"file_data":"data:application/pdf;base64,aGVsbG8=","filename":"report.pdf"}}]}`, string(raw))
}

func TestChatCompletionFileInputValidation(t *testing.T) {
	data, empty, url, id := "aGVsbG8=", "", "https://example.com/report.pdf", "file-123"
	for _, file := range []*schema.MessageInputFile{
		nil,
		{MessagePartCommon: schema.MessagePartCommon{URL: &url}},
		{MessagePartCommon: schema.MessagePartCommon{FileID: &id}},
		{MessagePartCommon: schema.MessagePartCommon{FileID: &id, Base64Data: &data, MIMEType: "application/pdf"}},
		{MessagePartCommon: schema.MessagePartCommon{Base64Data: &data}},
		{MessagePartCommon: schema.MessagePartCommon{Base64Data: &empty, MIMEType: "application/pdf"}},
		{},
	} {
		_, err := buildMessageFromUserInputMultiContent(&schema.Message{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{{Type: schema.ChatMessagePartTypeFileURL, File: file}},
		})
		require.Error(t, err)
	}
	for _, file := range []*schema.UserInputFile{
		{URL: url},
		{FileID: id},
		{FileID: id, Base64Data: data, MIMEType: "application/pdf"},
	} {
		_, err := agenticMessagesToMessages([]*schema.AgenticMessage{{
			Role: schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{schema.NewContentBlock(file)},
		}})
		require.Error(t, err)
	}
}
