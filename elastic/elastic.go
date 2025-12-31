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

func (ec *ElasticClient) IndexProfile(value []byte) error {
	profile, err := bytesToProfile(value)
	if err != nil {
		return err
	}

	doc := map[string]any{
		"id":         profile.ID,
		"username":   profile.Username,
		"full_name":  profile.FullName,
		"profileUrl": profile.ProfileURL,
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal profile: %w", err)
	}

	res, err := ec.client.Index(
		"profiles",
		bytes.NewReader(body),
		ec.client.Index.WithDocumentID(profile.ID),
		ec.client.Index.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch indexing failed: %s", res.String())
	}

	log.Printf("Indexed profile %s (%s) into Elasticsearch", profile.ID, profile.Username)
	return nil
}

func bytesToProfile(value []byte) (*model.Profile, error) {
	var profile model.Profile

	if err := json.Unmarshal(value, &profile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile: %w", err)
	}

	return &profile, nil
}
