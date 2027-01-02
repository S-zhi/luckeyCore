package router

import (
	"lucky_project/config"
	v2 "lucky_project/handler/v1"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	modelController := v2.NewModelController()
	datasetController := v2.NewDatasetController()
	trainingController := v2.NewTrainingResultController()
	baiduController := v2.NewBaiduController()
	coreServerController := v2.NewCoreServerController()

	r := gin.New()
	r.MaxMultipartMemory = 256 << 20 // 256MB
	r.Use(gin.Logger(), gin.Recovery())
	_ = r.SetTrustedProxies(nil)
	var origins []string
	if config.AppConfig != nil {
		origins = config.AppConfig.CORS.AllowedOrigins
	}
	r.Use(cors.New(corsConfig(origins)))
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
	})
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})

	v1Group := r.Group("/v1")
	{
		// Model routes
		models := v1Group.Group("/models")
		{
			models.POST("", modelController.CreateModel)
			models.GET("", modelController.GetAllModels)
			models.GET("/:id/download", modelController.DownloadModelFile)
			models.PATCH("/:id", modelController.UpdateModelMetadata)
			models.GET("/:id/storage-server", modelController.GetModelStorageServers)
			models.PATCH("/:id/storage-server", modelController.UpdateModelStorageServers)
			models.POST("/upload", modelController.UploadModelFile)
			models.DELETE("/by-filename", modelController.DeleteModelByFileName)
		}

		// Dataset routes
		datasets := v1Group.Group("/datasets")
		{
			datasets.POST("", datasetController.CreateDataset)
			datasets.GET("", datasetController.GetAllDatasets)
			datasets.GET("/:id/download", datasetController.DownloadDatasetFile)
			datasets.PATCH("/:id", datasetController.UpdateDatasetMetadata)
			datasets.GET("/:id/storage-server", datasetController.GetDatasetStorageServers)
			datasets.PATCH("/:id/storage-server", datasetController.UpdateDatasetStorageServers)
			datasets.POST("/upload", datasetController.UploadDatasetFile)
			datasets.DELETE("/by-filename", datasetController.DeleteDatasetByFileName)
		}

		// Training Result routes
		trainings := v1Group.Group("/training-results")
		{
			trainings.POST("", trainingController.CreateTrainingResult)
			trainings.GET("", trainingController.GetAllResults)
		}

		// Baidu Pan routes
		baidu := v1Group.Group("/baidu")
		{
			baidu.POST("/download", baiduController.DownloadFileToLocal)
		}

		// Core server routes
		coreServers := v1Group.Group("/core-servers")
		{
			coreServers.GET("", coreServerController.ListStorageServers)
		}
	}

	return r
}

var localOrigin = regexp.MustCompile(`^https?://(localhost|127[.]0[.]0[.]1)(:[0-9]+)?$`)

func corsConfig(origins []string) cors.Config {
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	switch {
	case slices.Contains(origins, "*"):
		cfg.AllowAllOrigins = true
		cfg.AllowCredentials = false
	case len(origins) == 0:
		cfg.AllowOriginFunc = localOrigin.MatchString
	default:
		cfg.AllowOriginFunc = func(origin string) bool { return slices.Contains(origins, origin) }
	}
	return cfg
}
