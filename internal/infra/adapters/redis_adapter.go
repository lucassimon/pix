package adapters

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

// CachePort é a porta de saída que define o contrato para a conexão com um cache.
// O core da sua aplicação só conhece esta interface.
type CachePort interface {
	GetClient() (*redis.Client, error)
	Disconnect(ctx context.Context) error
}

type RedisAdapter struct {
	client *redis.Client
}

func NewRedisAdapter(addr string) (CachePort, error) {
	opts := &redis.Options{
		Addr: addr,
		// PoolSize define o número máximo de conexões a serem criadas.
		PoolSize: 10,
		// IdleTimeout fecha as conexões ociosas que excederem este tempo.
		IdleTimeout: 10 * time.Minute,
	}

	client := redis.NewClient(opts)

	// Verifica se a conexão foi bem sucedida com um comando PING.
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &RedisAdapter{client: client}, nil
}

func (a *RedisAdapter) GetClient() (*redis.Client, error) {
	return a.client, nil
}

// Disconnect fecha a conexão com o Redis.
// Este método implementa a interface CachePort.
func (a *RedisAdapter) Disconnect(ctx context.Context) error {
	log.Println("Desconectando do Redis...")
	return a.client.Close()
}
