package main
import (
	"log"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	databaseURL := "postgres://user:pass@localhost:5432/db"
	database, err := pgxpool.New(ctx, databaseURL); if err != nil { log.Println(err); return }; defer database.Close()
	if err := database.Ping(ctx); err != nil { log.Println(err); return }; log.Println("connected")
}
