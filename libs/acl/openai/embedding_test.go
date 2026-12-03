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
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bytedance/mockey"
	"github.com/meguminnnnnnnnn/go-openai"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmbedStrings(t *testing.T) {

	ctx := context.Background()

	embedClient, err := NewEmbeddingClient(ctx, &EmbeddingConfig{
		ByAzure:    true,
		BaseURL:    "https://xxxx.com/api",
		APIKey:     "{your-api-key}",
		APIVersion: "2024-06-01",
		Model:      "gpt-4o-2024-05-13",
	})

	assert.NoError(t, err)

	defer mockey.Mock(mockey.GetMethod(embedClient.cli, "CreateEmbeddings")).Return(
		openai.EmbeddingResponse{
			Object: "xx",
			Data: []openai.Embedding{
				{
					Index:     0,
					Embedding: []float32{1, 2, 3},
				},
			},
			Model: openai.AdaEmbeddingV2,
			Usage: openai.Usage{
				PromptTokens:     100,
				CompletionTokens: 300,
				TotalTokens:      400,
			},
		}, nil).Build().Patch().UnPatch()

	embeddings, err := embedClient.EmbedStrings(ctx, []string{"how are you"})
	assert.NoError(t, err)
	assert.Len(t, embeddings, 1)
	assert.Equal(t, []float64{1, 2, 3}, embeddings[0])
}

func TestEmbedStringsResponseIndices(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    string
		want    [][]float64
		wantErr string
		base64  bool
	}{
		{name: "out of order", data: `[{"index":2,"embedding":[3]},{"index":0,"embedding":[1]},{"index":1,"embedding":[2]}]`, want: [][]float64{{1}, {2}, {3}}},
		{name: "omitted indices", data: `[{"embedding":[3]},{"embedding":[1]},{"embedding":[2]}]`, want: [][]float64{{3}, {1}, {2}}},
		{name: "all zero indices", data: `[{"index":0,"embedding":[3]},{"index":0,"embedding":[1]},{"index":0,"embedding":[2]}]`, want: [][]float64{{3}, {1}, {2}}},
		{name: "duplicate", data: `[{"index":1,"embedding":[3]},{"index":0,"embedding":[1]},{"index":1,"embedding":[2]}]`, wantErr: "duplicate embedding response index"},
		{name: "out of range", data: `[{"index":3,"embedding":[3]},{"index":0,"embedding":[1]},{"index":1,"embedding":[2]}]`, wantErr: "index out of range"},
		{name: "negative", data: `[{"index":-1,"embedding":[3]},{"index":0,"embedding":[1]},{"index":1,"embedding":[2]}]`, wantErr: "index out of range"},
		{name: "missing vector", data: `[{"index":0,"embedding":[1]},{"index":1,"embedding":[2]}]`, wantErr: "count mismatch"},
		{name: "extra vector", data: `[{"embedding":[1]},{"embedding":[2]},{"embedding":[3]},{"embedding":[4]}]`, wantErr: "count mismatch"},
		{name: "base64 out of order", data: `[{"index":2,"embedding":"AABAQA=="},{"index":0,"embedding":"AACAPw=="},{"index":1,"embedding":"AAAAQA=="}]`, want: [][]float64{{1}, {2}, {3}}, base64: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"object":"list","data":`+tc.data+`}`)
			}))
			defer server.Close()
			cfg := &EmbeddingConfig{BaseURL: server.URL, Model: "embedding-test", HTTPClient: server.Client()}
			if tc.base64 {
				format := EmbeddingEncodingFormatBase64
				cfg.EncodingFormat = &format
			}
			client, err := NewEmbeddingClient(context.Background(), cfg)
			require.NoError(t, err)
			vectors, err := client.EmbedStrings(context.Background(), []string{"first", "second", "third"})
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, vectors)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, vectors)
		})
	}
}
