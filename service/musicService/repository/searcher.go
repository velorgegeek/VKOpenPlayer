package repository

import (
	"VKOpenPlayer/service/musicService/DTO"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/esdsl"
)

type Searcher interface {
	Search(ctx context.Context, query string) (*DTO.SearchResponse, error)
}

var (
	ConfigInvalidCertificate = errors.New("Некорректный сертификат")
	ConfigInvalidAddres      = errors.New("Некорректный адрес")
	ConfigInvalidLogin       = errors.New("Некорректный логин")
	ConfigInvalidPassword    = errors.New("Некорректный пароль")
)

var (
	SearchResultEmpty = errors.New("Ничего не найдено")
)

type ElasticConfig struct {
	Addres   string
	Login    string
	Password string
	CaCert   string
}

func (c *ElasticConfig) Validate() error {
	if c.Addres == "" {
		return ConfigInvalidAddres
	}
	if c.Login == "" {
		return ConfigInvalidLogin
	}
	if c.Password == "" {
		return ConfigInvalidPassword
	}
	if c.CaCert == "" {
		return ConfigInvalidCertificate
	}

	return nil
}

type ElasticSearch struct {
	es *elasticsearch.TypedClient
}

func (s *ElasticSearch) Search(ctx context.Context, query string) (*DTO.SearchResponse, error) {
	res, err := s.es.Search().Index("music_search").
		Query(esdsl.NewBoolQuery().
			Should(esdsl.NewMatchBoolPrefixQuery("title", query),
				esdsl.NewMatchQuery("title", query).Fuzziness(esdsl.NewFuzziness().String("AUTO")))).Do(ctx)

	if err != nil {
		return nil, err
	}
	if len(res.Hits.Hits) == 0 {
		return nil, SearchResultEmpty
	}
	result := make([]DTO.SearchDTO, 0, len(res.Hits.Hits))

	for _, hit := range res.Hits.Hits {
		var item DTO.SearchDTO
		if err := json.Unmarshal(hit.Source_, &item); err != nil {
			return nil, fmt.Errorf("декодирование : %w", err)
		}
		result = append(result, item)
	}
	return &DTO.SearchResponse{Result: &result}, nil

}

func NewElasticSearch(config ElasticConfig) (*ElasticSearch, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	caCert, err := os.ReadFile(config.CaCert)
	if err != nil {
		return nil, fmt.Errorf("read Elasticsearch CA certificate: %w", err)
	}
	es, err := elasticsearch.NewTyped(
		elasticsearch.WithAddresses(config.Addres),
		elasticsearch.WithBasicAuth(config.Login, config.Password),
		elasticsearch.WithCACert(caCert))
	if err != nil {
		return nil, err
	}
	elastic := ElasticSearch{es: es}
	return &elastic, nil
}
