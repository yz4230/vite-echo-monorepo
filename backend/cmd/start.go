package cmd

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/yz4230/vite-echo-monorepo/api"
	"github.com/yz4230/vite-echo-monorepo/handlers"
)

var startFlags struct {
	port   int
	static string
}

func preferredPort() int {
	if env := os.Getenv("PORT"); env != "" {
		if port, err := strconv.Atoi(env); err == nil {
			return port
		} else {
			panic(fmt.Sprintf("Invalid PORT environment variable: %v", err))
		}
	}
	return startFlags.port
}

// startCmd represents the start command
var startCmd = &cobra.Command{
	Use: "start",
	Run: func(cmd *cobra.Command, args []string) {
		e := echo.New()
		e.HideBanner = true
		e.HidePort = true
		setupMiddlewares(e)

		server, err := api.NewServer(handlers.NewPetstoreHandler())
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to create API server")
		}

		e.Static("/", startFlags.static)
		e.Any("/api/*", echo.WrapHandler(http.StripPrefix("/api", server)))

		log.Info().Int("port", preferredPort()).Msg("Starting server")
		if err := e.Start(fmt.Sprintf(":%d", preferredPort())); err != nil {
			log.Error().Err(err).Msg("Server exited with error")
		}
	},
}

func setupMiddlewares(e *echo.Echo) {
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestID())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req, res := c.Request(), c.Response()
			reqID := res.Header().Get(echo.HeaderXRequestID)
			logger := log.With().Str("request_id", reqID).Logger()
			c.SetRequest(req.WithContext(logger.WithContext(req.Context())))
			return next(c)
		}
	})
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:       true,
		LogStatus:    true,
		LogMethod:    true,
		LogLatency:   true,
		LogError:     true,
		LogRequestID: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			zerolog.Ctx(c.Request().Context()).Info().
				Str("method", v.Method).
				Str("uri", v.URI).
				Int("status", v.Status).
				Str("latency", v.Latency.String()).
				Str("request_id", v.RequestID).
				Msg("Handled request")
			return nil
		},
	}))
}

func init() {
	rootCmd.AddCommand(startCmd)

	startCmd.Flags().IntVarP(&startFlags.port, "port", "p", 8080, "Port to run the server on")
	startCmd.Flags().StringVarP(&startFlags.static, "static", "s", "./static", "Path to static files")
}
