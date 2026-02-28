
package memory

import (
    "context"
    "github.com/qdrant/go-client/qdrant"
)

type QdrantStore struct {
    Client *qdrant.Client
    Collection string
}

func NewQdrant(url, collection string) (*QdrantStore, error) {
    client, err := qdrant.NewClient(&qdrant.Config{
        Host: url,
        Port: 6333,
    })
    if err != nil {
        return nil, err
    }

    return &QdrantStore{
        Client: client,
        Collection: collection,
    }, nil
}

func (q *QdrantStore) SaveVector(id uint64, vector []float32) error {
    _, err := q.Client.Upsert(context.Background(), &qdrant.UpsertPoints{
        CollectionName: q.Collection,
        Points: []*qdrant.PointStruct{
            {
                Id:      &qdrant.PointId{PointIdOptions: &qdrant.PointId_Num{Num: id}},
                Vectors: &qdrant.Vectors{VectorsOptions: &qdrant.Vectors_Vector{Vector: vector}},
            },
        },
    })
    return err
}

func (q *QdrantStore) SearchVector(vector []float32) error {
    _, err := q.Client.Search(context.Background(), &qdrant.SearchPoints{
        CollectionName: q.Collection,
        Vector: vector,
        Limit: 5,
    })
    return err
}
