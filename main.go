package main
import (
	"os"
	"log"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	databaseURL := os.Getenv("DATABASE_URL"); if databaseURL == "" { log.Println("DATABASE_URL is required"); return }
	database, err := pgxpool.New(ctx, databaseURL); if err != nil { log.Println(err); return }; defer database.Close()
	if err := database.Ping(ctx); err != nil { log.Println(err); return }; log.Println("connected")
}
