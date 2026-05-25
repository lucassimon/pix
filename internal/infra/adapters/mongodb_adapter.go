package adapters

import (
	"context"
	"log"
	"time"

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
	// Configuração do Pool de conexões

	// MaxPoolSize: número máximo de conexões simultâneas (padrão é 100)
	clientOptions.SetMaxPoolSize(50)

	// MinPoolSize: número mínimo de conexões ociosas mantidas (opcional)
	clientOptions.SetMinPoolSize(10)

	// MaxConnIdleTime: quanto tempo uma conexão pode ficar ociosa antes de ser removida
	clientOptions.SetMaxConnIdleTime(30 * time.Second)

	// Cria o cliente com o contexto
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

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
