package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"io"
	"os"
)

func main() {
	f, err := os.Open("test_data/elephant.csv")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	csvReader := csv.NewReader(f)

	embed := make([]*ai_bots.Embed, 0)

	csvReader.Comma = ';'
	var header []string

	for {
		rec, err := csvReader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
		}
		if header == nil {
			header = rec
			continue
		}

		content := ""
		meta := make(map[string]any)

		for k, v := range rec {
			content += fmt.Sprintf("%s: %s\n", header[k], v)
			meta[header[k]] = v
		}

		metaBody, _ := json.Marshal(meta)

		embed = append(embed, &ai_bots.Embed{
			Content:  content,
			Metadata: metaBody,
		})
	}

	cli, err := flow.NewClient[ai_bots.EmbeddingServiceClient]("10.9.8.111:8500", model.ServiceName, ai_bots.NewEmbeddingServiceClient)
	if err != nil {
		panic(err.Error())
	}

	api := func() ai_bots.EmbeddingServiceClient {
		return cli.Api
	}

	defer cli.Close()

	_, err = api().CreateEmbedding(context.Background(), &ai_bots.CreateEmbeddingRequest{
		DomainId:  1,
		ProfileId: 1,
		Embed:     embed,
	})

	if err != nil {
		panic(err.Error())
	}
}
