# ES9 Indexer

[English](README.md)

为 [Eino](https://github.com/cloudwego/eino) 实现的 Elasticsearch 9.x 索引器，实现了 `Indexer` 接口。这使得可以与 Eino 的向量存储和检索系统无缝集成，从而增强语义搜索能力。

## 功能特性

- 实现 `github.com/cloudwego/eino/components/indexer.Indexer`
- 易于集成 Eino 的索引系统
- 可配置 Elasticsearch 参数
- 支持向量相似度搜索
- 批量索引操作
- 自定义字段映射支持
- 灵活的文档向量化

## 安装

```bash
go get github.com/cloudwego/eino-ext/components/indexer/es9@latest
```

## 快速开始

这里是使用索引器的快速示例，更多细节请阅读 components/indexer/es9/examples/indexer/add_documents.go：

```go
import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/schema"
	"github.com/elastic/go-elasticsearch/v9"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/indexer/es9"
)

const (
	indexName          = "eino_example"
	fieldContent       = "content"
	fieldContentVector = "content_vector"
	fieldExtraLocation = "location"
	docExtraLocation   = "location"
)

func main() {
	ctx := context.Background()

	username := os.Getenv("ES_USERNAME")
	password := os.Getenv("ES_PASSWORD")
	// 准备 CA 证书（ES9 默认启用 TLS，需要提供自定义证书的 CA）
	httpCACertPath := os.Getenv("ES_HTTP_CA_CERT_PATH")

	var cert []byte
	var err error
	if httpCACertPath != "" {
		cert, err = os.ReadFile(httpCACertPath)
		if err != nil {
			log.Fatalf("read file failed, err=%v", err)
		}
	}

	// 1. 创建 ES 客户端
	client, _ := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{"https://localhost:9200"},
		Username:  username,
		Password:  password,
		CACert:    cert,
	})

	// 2. 定义 Index Spec（选填：如果索引不存在，将自动创建）
	indexSpec := &es9.IndexSpec{
		Settings: map[string]any{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		Mappings: map[string]any{
			"properties": map[string]any{
				fieldContentVector: map[string]any{
					"type":            "dense_vector",
					"dims":            1536,
					"index":           true,
					"similarity":      "l2_norm",
				},
			},
		},
	}

	// 3. 创建 embedding 组件 (使用 Ark)
	// 请将 "ARK_API_KEY", "ARK_REGION", "ARK_MODEL" 替换为实际配置
	emb, _ := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Region: os.Getenv("ARK_REGION"),
		Model:  os.Getenv("ARK_MODEL"),
	})

	// 4. 准备文档
	// 文档通常包含 ID 和 Content
	// 也可以包含额外的 Metadata 用于过滤或其他用途
	docs := []*schema.Document{
		{
			ID:      "1",
			Content: "Eiffel Tower: Located in Paris, France.",
			MetaData: map[string]any{
				docExtraLocation: "France",
			},
		},
		{
			ID:      "2",
			Content: "The Great Wall: Located in China.",
			MetaData: map[string]any{
				docExtraLocation: "China",
			},
		},
	}

	// 5. 创建 ES 索引器组件
	indexer, _ := es9.NewIndexer(ctx, &es9.IndexerConfig{
		Client:    client,
		Index:     indexName,
		IndexSpec: indexSpec, // 添加此项以启用自动索引创建
		BatchSize: 10,
		// DocumentToFields 指定如何将文档字段映射到 ES 字段
		DocumentToFields: func(ctx context.Context, doc *schema.Document) (field2Value map[string]es9.FieldValue, err error) {
			return map[string]es9.FieldValue{
				fieldContent: {
					Value:    doc.Content,
					EmbedKey: fieldContentVector, // 对文档内容进行向量化并保存到 "content_vector" 字段
				},
				fieldExtraLocation: {
					// 额外的 metadata 字段
					Value: doc.MetaData[docExtraLocation],
				},
			}, nil
		},
		// 提供 embedding 组件用于向量化
		Embedding: emb,
	})

	// 6. 索引文档
	ids, err := indexer.Store(ctx, docs)
	if err != nil {
		fmt.Printf("index error: %v\n", err)
		return
	}
	fmt.Println("indexed ids:", ids)
}
```

## 配置

可以使用 `IndexerConfig` 结构体配置索引器：

```go
type IndexerConfig struct {
    Client *elasticsearch.Client // 必填: Elasticsearch 客户端实例
    Index  string                // 必填: 存储文档的索引名称
    IndexSpec *IndexSpec         // 选填: 用于自动创建索引的设置和映射。
                                 // 如果提供，索引器将在初始化（NewIndexer）时检查索引是否存在。
                                 // 如果不存在，将使用提供的 Spec 创建索引；如果已存在，则不执行任何操作。
    BatchSize int                // 选填: 用于 embedding 的最大文本数量 (默认: 5)

    // 必填: 将 Document 字段映射到 Elasticsearch 字段的函数
    DocumentToFields func(ctx context.Context, doc *schema.Document) (map[string]FieldValue, error)

    // 选填: 仅在需要向量化时必填
    Embedding embedding.Embedder
}

// IndexSpec 定义了索引的设置和映射
type IndexSpec struct {
    Settings map[string]any `json:"settings,omitempty"`
    Mappings map[string]any `json:"mappings,omitempty"`
    Aliases  map[string]any `json:"aliases,omitempty"`
}

// FieldValue 定义了字段应如何存储和向量化
type FieldValue struct {
    Value     any    // 要存储的原始值
    EmbedKey  string // 如果设置，Value 将被向量化并保存
    Stringify func(val any) (string, error) // 选填: 自定义字符串转换
}
```

## 完整示例

- [Indexer 示例](./examples/indexer)
- [带稀疏向量的 Indexer 示例](./examples/indexer_with_sparse_vector)

## 更多详情

- [Eino 文档](https://www.cloudwego.io/zh/docs/eino/)
- [Elasticsearch Go Client 文档](https://github.com/elastic/go-elasticsearch)
## 示例

查看以下示例了解更多用法：

- [基础索引器](./examples/indexer/)
- [稀疏向量索引器](./examples/indexer_with_sparse_vector/)


## 批量写入错误

BulkIndexer 的请求或单条文档失败回调报告错误时，即使 Close 成功，Store 也返回错误而不是文档 ID。Store 不具备事务原子性：失败前已被 Elasticsearch 确认的文档可能已经写入，返回错误不意味着回滚，也不代表可以无条件重试。

## Worker 生命周期与取消

每次 Store 独立持有 BulkIndexer，Flush HTTP 请求继承 Store 的 Context。映射、向量化或入队失败时，先取消 Flush Context，再关闭队列并等待 Worker 退出，保留原始错误。成功路径在最终 Flush 完成后回收 Worker。已发送的写入无法回滚，不响应 Context 取消的自定义 Transport 仍可能阻塞退出，调用方应合理设置 Store 与客户端超时。

## 批量写入确认

Store 成功要求每条输入文档均收到成功的 index 响应（单条状态码 200 或 201）。确认缺失或成功状态码无效时，即使批量请求返回 HTTP 200，仍返回错误而不是文档 ID。此检查在 SDK Worker 结束后检测确认缺失，不能防止 SDK 内部的所有畸形响应问题（例如响应条目过多）。

## 索引初始化错误

索引存在性检查与创建失败时返回 HTTP 状态，不将服务端原始响应体复制到错误信息中，避免读取已关闭的响应体或暴露任意服务端内容。每个初始化响应体只关闭一次。
