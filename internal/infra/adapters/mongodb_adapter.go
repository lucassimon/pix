package adapters

import (
	"context"
	"log"

	// Importa a interface

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DatabasePort interface {
	GetClient() (*mongo.Client, error)
	Disconnect(ctx context.Context) error
}

// MongoAdapter é a nossa implementação concreta da interface DatabasePort.
type MongoAdapter struct {
	client *mongo.Client
}

// NewMongoAdapter cria e retorna uma nova instância do adaptador.
func NewMongoAdapter(ctx context.Context, uri string) (DatabasePort, error) {
	clientOptions := options.Client().ApplyURI(uri)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Verifica se a conexão foi bem sucedida.
	if err = client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &MongoAdapter{client: client}, nil
}

// GetClient retorna a instância do cliente MongoDB.
// Este método implementa a interface DatabasePort.
func (a *MongoAdapter) GetClient() (*mongo.Client, error) {
	return a.client, nil
}

// Disconnect fecha a conexão com o MongoDB.
// Este método implementa a interface DatabasePort.
func (a *MongoAdapter) Disconnect(ctx context.Context) error {
	log.Println("Desconectando do MongoDB...")
	return a.client.Disconnect(ctx)
}
