package cmd

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/mgurbuz-tr/bff/config"
	handler "github.com/mgurbuz-tr/bff/handlers"
	"github.com/mgurbuz-tr/bff/internal/grpcclient"
	"github.com/mgurbuz-tr/bff/internal/pb"
	"github.com/mgurbuz-tr/bff/internal/repository"
	"github.com/mgurbuz-tr/bff/internal/service"
	"github.com/mgurbuz-tr/bff/logger"
	"go.uber.org/zap"
)

func Execute() {
	log := logger.NewLogger()
	cfg, err := config.Load(".env")
	if err != nil {
		log.GetLog().Error("load config fail", zap.Error(err))
		panic(err)
	}

	fmt.Printf("App Environment: %s\n", cfg.AppEnv)
	app := fiber.New()

	userConn, err := grpcclient.ConnectNewClient("localhost", cfg.UserServiceHost)
	if err != nil {
		panic(err)
	}

	courseConn, err := grpcclient.ConnectNewClient("localhost", cfg.CourseServiceHost)
	if err != nil {
		panic(err)
	}

	uxcConn, err := grpcclient.ConnectNewClient("localhost", cfg.UserXCourseServiceHost)
	if err != nil {
		panic(err)
	}

	userClient := pb.NewUserServiceClient(userConn)
	courseClient := pb.NewCourseServiceClient(courseConn)
	uxcClient := pb.NewUserXCourseServiceClient(uxcConn)

	userRepo := repository.NewUserRepository(userClient)
	courseRepo := repository.NewCourseRepository(courseClient)
	uxcRepo := repository.NewUserXCourseRepository(uxcClient)

	getAllService := service.NewGetAllService(userRepo, courseRepo, uxcRepo)
	getAllMobileService := service.NewGetAllMobileService(userRepo, courseRepo, uxcRepo)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to the BFF Service!")
	})
	app.Get("/getall", handler.GetAllHandler(getAllService))
	app.Get("/mobile/getall", handler.GetAllMobileHandler(getAllMobileService))

	log.GetLog().Info("🚀 Server running at port: " + cfg.RestPort)
	if err := app.Listen(":" + cfg.RestPort); err != nil {
		log.GetLog().Fatal("server error", zap.Error(err))
	}
}
