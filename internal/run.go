package internal

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"BE-FINANCE/internal/app"
	"BE-FINANCE/internal/delivery/http/routes"
	"BE-FINANCE/internal/infrastructure/config"
)

func Run() {
	config.InitConfig()

	db, err := app.InitDatabase()
	if err != nil {
		log.Fatalf("Gagal inisialisasi database: %v", err)
	}

	repos := app.InitRepositories(db)
	authUC := app.InitializeAuthUsecase(repos, config.AppConfig)
	userUC := app.InitializeUserManagementUsecase(repos, config.AppConfig)
	employeeUC := app.InitializeEmployeeUsecase(repos)
	coaUC := app.InitializeCOAUsecase(repos)
	vendorUC := app.InitializeVendorUsecase(repos)
	customerUC := app.InitializeCustomerUsecase(repos)
	itemUC := app.InitializeItemUsecase(repos)
	bankUC := app.InitializeBankUsecase(repos)

	r := app.BuildRouter()
	routes.RegisterWebsRoutes(r, authUC, userUC, employeeUC, coaUC, vendorUC, customerUC, itemUC, bankUC, config.AppConfig.JwtSecret)

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Server berjalan di %s:%s", config.AppConfig.Host, config.AppConfig.Port)
		if err := r.Listen(config.AppConfig.Host + ":" + config.AppConfig.Port); err != nil {
			serverErr <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case <-stop:
		log.Println("Sinyal shutdown diterima")
	case err := <-serverErr:
		log.Fatalf("Gagal menjalankan HTTP server: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	if err := r.Shutdown(); err != nil {
		log.Printf("Gagal shutdown server: %v", err)
	}

	if err := app.CloseDatabase(db); err != nil {
		log.Printf("Gagal menutup database: %v", err)
	}
}
