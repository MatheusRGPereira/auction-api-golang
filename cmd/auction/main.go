package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
		return
	}

	a, err := NewMongoDBConnection(ctx)
	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
		return
	}

	print(a)
	print("Carregou carai")
}

func NewMongoDBConnection(ctx context.Context) (*mongo.Database, error) {
	// Carrega a URL do ambiente (certifique-se que a chave é a mesma do seu .env)
	uri := os.Getenv("MONGODB_URL")

	// Tenta criar a conexão
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		// Se falhar, retorna o erro IMEDIATAMENTE e não tenta fazer o Ping
		return nil, fmt.Errorf("falha ao inicializar client mongo: %w", err)
	}

	// Tenta verificar se o banco responde (Ping)
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("falha ao pingar mongo: %w", err)
	}

	// Retorna o banco configurado
	return client.Database("auctiondb"), nil
}
