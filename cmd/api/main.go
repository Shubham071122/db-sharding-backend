package main

import (

	"github.com/shubham071122/db-sharding-backend/internal/config"
	"github.com/shubham071122/db-sharding-backend/internal/database"
)

func main(){
	cfg := config.LoadConfig()

	shard1DB := database.ConnectPostgres(&cfg.Shard1)
	shard2DB := database.ConnectPostgres(&cfg.Shard2)

	defer shard1DB.Close()
	defer shard2DB.Close()

}
