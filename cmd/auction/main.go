package main

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/database/mongodb"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/api/web/controller/auction_controller"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/api/web/controller/bid_controller"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/api/web/controller/user_controller"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/database/auction"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/database/bid"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/database/user"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/auction_usecase"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/bid_usecase"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/user_usecase"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
		return
	}

	databaseConnection, err := mongodb.NewMongoDBConnection(ctx)
	if err != nil {
		log.Fatal("Error connecting to MongoDB:", err)
		return
	}

	router := gin.Default()

	userController, bidController, auctionsController := initDependencies(databaseConnection)

	router.GET("/auction", auctionsController.FindAuctions)
	router.GET("/auction/:auctionId", auctionsController.FindAuctionById)
	router.POST("/auction", auctionsController.CreateAuction)
	router.GET("/auction/winner/:auctionId", auctionsController.FindWinningBidByAuctionID)
	router.POST("/bid", bidController.CreateBid)
	router.GET("/bid/:auctionId", bidController.FindBidByAuctionId)
	router.GET("/user/:userId", userController.FindUserById)

	router.Run(":8080")
}

func initDependencies(database *mongo.Database) (
	userController *user_controller.UserController,
	bidController *bid_controller.BidController,
	auctionController *auction_controller.AuctionController,
) {
	auctionRepository := auction.NewAuctionRepository(database)
	bidRepository := bid.NewBidRepository(database, auctionRepository)
	userRepository := user.NewUserRepository(database)

	print(bidRepository)

	userController = user_controller.NewUserController(
		user_usecase.NewUserUseCase(userRepository))
	auctionController = auction_controller.NewAuctionController(
		auction_usecase.NewAuctionUseCase(auctionRepository, bidRepository))
	bidController = bid_controller.NewBidController(bid_usecase.NewBidUseCase(bidRepository))

	return userController, bidController, auctionController
}

// func NewMongoDBConnection(ctx context.Context) (*mongo.Database, error) {
// 	uri := os.Getenv("MONGODB_URL")

// 	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
// 	if err != nil {
// 		// Se falhar, retorna o erro IMEDIATAMENTE e não tenta fazer o Ping
// 		return nil, fmt.Errorf("falha ao inicializar client mongo: %w", err)
// 	}

// 	// Tenta verificar se o banco responde (Ping)
// 	if err := client.Ping(ctx, nil); err != nil {
// 		return nil, fmt.Errorf("falha ao pingar mongo: %w", err)
// 	}

// 	// Retorna o banco configurado
// 	return client.Database("auctiondb"), nil
// }
