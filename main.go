package main

import (
	"Pairotto/Pairotto/dao/mongodb"
	"Pairotto/Pairotto/dao/repository"
	// ... other imports: gin, log, etc.
)

func main() {
	// 1. Initialize logger, config, etc.

	// 2. Initialize MongoDB client (must happen before repo creation)
	_ = mongodb.GetInstance() // Ensure client is connected

	// 3. Create repository AFTER DB is ready
	cnCallRepo := repository.NewCnCallRepository()
	repository.InitCnCallIndexes(cnCallRepo)

	// 4. Create service with injected repo
	volcanoCallBackService := &VolcanoCallBackService{
		CnRepo: cnCallRepo,
	}

	// 5. Create handler with injected service
	handler := &VolcanoHandler{
		Service: volcanoCallBackService,
	}

	// 7. Register routes
	router := gin.Default()
	router.POST("/api/cn-call/import-csv", handler.ImportCnCallDataFromCSV)
	router.POST("/api/volcano/callback", handler.HandleCallRecordCallback) // or your actual path

	// 8. Start server
	router.Run(":8080")
}