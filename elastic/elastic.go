package elastic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Foxtrot-14/FitRang/indexing-worker/model"
	elasticsearch "github.com/elastic/go-elasticsearch/v8"
)

type ElasticClient struct {
	client *elasticsearch.Client
}

func NewElasticClient(url string) (*ElasticClient, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{url},
	}
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &ElasticClient{client: es}, nil
}

func (ec *ElasticClient) IndexProfile(profile *model.Profile) error {
	data := map[string]any{
		"username":    profile.Username,
		"name":        profile.FullName,
		"profile_url": profile.ProfileURL,
	}
	body, _ := json.Marshal(data)

	res, err := ec.client.Index(
		"profile",
		bytes.NewReader(body),
		ec.client.Index.WithDocumentID(profile.Username),
		ec.client.Index.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch indexing failed: %s", res.String())
	}

	log.Printf("Indexed profile %s into ElasticSearch", profile.Username)
	return nil
}
