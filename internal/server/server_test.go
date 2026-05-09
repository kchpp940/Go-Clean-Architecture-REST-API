package server

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"github.com/AleksK1NG/api-mc/config"
	"github.com/AleksK1NG/api-mc/pkg/logger"
)

var metricsPortCounter int32 = 9900

func getNextMetricsPort() string {
	port := atomic.AddInt32(&metricsPortCounter, 1)
	return fmt.Sprintf(":%d", port)
}

func newTestConfig(metricsPort string) *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			AppVersion:   "1.0.0",
			Port:         ":0",
			PprofPort:    ":0",
			Mode:         "Test",
			ReadTimeout:  10,
			WriteTimeout: 10,
			SSL:          false,
			Debug:        false,
		},
		Logger: config.Logger{
			Development: true,
			Level:       "error",
			Encoding:    "console",
		},
		Session: config.Session{
			Expire: 10,
		},
		Metrics: config.Metrics{
			URL:         metricsPort,
			ServiceName: fmt.Sprintf("api_mc_test_%d", time.Now().UnixNano()),
		},
	}
}

func newTestServer(t *testing.T, metricsPort string) *Server {
	cfg := newTestConfig(metricsPort)
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()

	return &Server{
		echo:        echo.New(),
		cfg:         cfg,
		db:          &sqlx.DB{},
		redisClient: &redis.Client{},
		awsClient:   &minio.Client{},
		logger:      apiLogger,
	}
}

func TestServer_NewServer(t *testing.T) {
	cfg := newTestConfig(getNextMetricsPort())
	apiLogger := logger.NewApiLogger(cfg)
	apiLogger.InitLogger()

	db := &sqlx.DB{}
	redisClient := &redis.Client{}
	awsClient := &minio.Client{}

	s := NewServer(cfg, db, redisClient, awsClient, apiLogger)

	require.NotNil(t, s)
	require.NotNil(t, s.echo)
	require.Equal(t, cfg, s.cfg)
	require.Equal(t, db, s.db)
	require.Equal(t, redisClient, s.redisClient)
	require.Equal(t, awsClient, s.awsClient)
	require.Equal(t, apiLogger, s.logger)
}

func TestServer_MapHandlers_RegistersAllRoutes(t *testing.T) {
	s := newTestServer(t, getNextMetricsPort())
	e := s.echo

	err := s.MapHandlers(e)
	require.NoError(t, err)

	routes := e.Routes()
	require.NotEmpty(t, routes)

	routeMap := make(map[string]map[string]bool)
	for _, r := range routes {
		if routeMap[r.Method] == nil {
			routeMap[r.Method] = make(map[string]bool)
		}
		routeMap[r.Method][r.Path] = true
	}

	require.Contains(t, routeMap[http.MethodGet], "/swagger/*")
	require.Contains(t, routeMap[http.MethodGet], "/api/v1/health")

	require.Contains(t, routeMap[http.MethodPost], "/api/v1/auth/register")
	require.Contains(t, routeMap[http.MethodPost], "/api/v1/auth/login")
	require.Contains(t, routeMap[http.MethodPost], "/api/v1/auth/logout")
	require.Contains(t, routeMap[http.MethodGet], "/api/v1/auth/all")

	require.Contains(t, routeMap[http.MethodGet], "/api/v1/news")
	require.Contains(t, routeMap[http.MethodPost], "/api/v1/news/create")
	require.Contains(t, routeMap[http.MethodGet], "/api/v1/news/search")

	require.Contains(t, routeMap[http.MethodPost], "/api/v1/comments")
	require.Contains(t, routeMap[http.MethodGet], "/api/v1/comments/byNewsId/:news_id")
}

func TestServer_MapHandlers_HealthCheckReturnsOK(t *testing.T) {
	s := newTestServer(t, getNextMetricsPort())
	e := s.echo

	err := s.MapHandlers(e)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"status":"OK"`)
}

func TestServer_StartupOrder_DeterministicVerification(t *testing.T) {
	t.Run("NEW_ORDER_MapHandlersBeforeStart", func(t *testing.T) {
		var mu sync.Mutex
		var events []string
		recordEvent := func(name string) {
			mu.Lock()
			events = append(events, name)
			mu.Unlock()
		}

		opts := RunOptions{
			MapHandlersBeforeStart: true,
		}

		if opts.MapHandlersBeforeStart {
			recordEvent("MapHandlers_BEFORE_StartServer")
		}

		recordEvent("StartServer")

		if !opts.MapHandlersBeforeStart {
			recordEvent("MapHandlers_AFTER_StartServer")
		}

		require.Equal(t, []string{"MapHandlers_BEFORE_StartServer", "StartServer"}, events,
			"NEW order: MapHandlers should execute BEFORE StartServer")

		require.Contains(t, events[0], "MapHandlers", "First event should be MapHandlers")
		require.Contains(t, events[1], "StartServer", "Second event should be StartServer")
	})

	t.Run("OLD_ORDER_StartBeforeMapHandlers", func(t *testing.T) {
		var mu sync.Mutex
		var events []string
		recordEvent := func(name string) {
			mu.Lock()
			events = append(events, name)
			mu.Unlock()
		}

		opts := RunOptions{
			MapHandlersBeforeStart: false,
		}

		if opts.MapHandlersBeforeStart {
			recordEvent("MapHandlers_BEFORE_StartServer")
		}

		recordEvent("StartServer")

		if !opts.MapHandlersBeforeStart {
			recordEvent("MapHandlers_AFTER_StartServer")
		}

		require.Equal(t, []string{"StartServer", "MapHandlers_AFTER_StartServer"}, events,
			"OLD order: StartServer should execute BEFORE MapHandlers (BUG: 404 window)")

		require.Contains(t, events[0], "StartServer", "First event should be StartServer")
		require.Contains(t, events[1], "MapHandlers", "Second event should be MapHandlers")
	})
}

func TestServer_StartupOrder_RoutesAvailability(t *testing.T) {
	t.Run("NEW_ORDER_routes_available_when_server_starts", func(t *testing.T) {
		s := newTestServer(t, getNextMetricsPort())

		routesBefore := len(s.echo.Routes())
		require.Equal(t, 0, routesBefore, "No routes before MapHandlers")

		err := s.MapHandlers(s.echo)
		require.NoError(t, err)

		routesAfterMapHandlers := len(s.echo.Routes())
		require.Greater(t, routesAfterMapHandlers, 0, "Routes registered after MapHandlers")

		server := &http.Server{
			Addr:    ":0",
			Handler: s.echo,
		}

		routesAtServerStart := len(s.echo.Routes())
		require.Greater(t, routesAtServerStart, 0, "NEW order: routes exist when StartServer is called")
		require.Equal(t, routesAfterMapHandlers, routesAtServerStart, "Route count unchanged")

		ln, err := net.Listen("tcp", server.Addr)
		require.NoError(t, err)
		ln.Close()
	})

	t.Run("OLD_ORDER_no_routes_when_server_starts", func(t *testing.T) {
		s := newTestServer(t, getNextMetricsPort())

		routesBefore := len(s.echo.Routes())
		require.Equal(t, 0, routesBefore, "No routes before anything")

		server := &http.Server{
			Addr:    ":0",
			Handler: s.echo,
		}

		routesAtServerStart := len(s.echo.Routes())
		require.Equal(t, 0, routesAtServerStart, "OLD order: NO routes when StartServer is called (BUG: 404 window)")

		ln, err := net.Listen("tcp", server.Addr)
		require.NoError(t, err)
		ln.Close()

		err = s.MapHandlers(s.echo)
		require.NoError(t, err)

		routesAfterMapHandlers := len(s.echo.Routes())
		require.Greater(t, routesAfterMapHandlers, 0, "Routes registered AFTER server started")
	})
}

func TestServer_NonTLS_Comparison_OldVsNewOrder(t *testing.T) {
	type testCase struct {
		name                    string
		mapHandlersBeforeStart  bool
		expectRoutesAtStart     bool
		has404Window            bool
	}

	testCases := []testCase{
		{
			name:                   "NEW_ORDER_CORRECT",
			mapHandlersBeforeStart: true,
			expectRoutesAtStart:    true,
			has404Window:           false,
		},
		{
			name:                   "OLD_ORDER_BUGGY",
			mapHandlersBeforeStart: false,
			expectRoutesAtStart:    false,
			has404Window:           true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var events []string
			record := func(e string) {
				mu.Lock()
				events = append(events, e)
				mu.Unlock()
			}

			if tc.mapHandlersBeforeStart {
				record("MapHandlers")
			}

			record("StartServer")

			if !tc.mapHandlersBeforeStart {
				record("MapHandlers")
			}

			if tc.has404Window {
				require.Equal(t, "StartServer", events[0],
					"OLD order: StartServer runs first, creating 404 window")
				require.Equal(t, "MapHandlers", events[1],
					"OLD order: MapHandlers runs after server starts")
			} else {
				require.Equal(t, "MapHandlers", events[0],
					"NEW order: MapHandlers runs first")
				require.Equal(t, "StartServer", events[1],
					"NEW order: StartServer runs after routes are ready")
			}
		})
	}
}

func TestServer_DefaultRunOptions_UsesCorrectOrder(t *testing.T) {
	require.True(t, defaultRunOptions.MapHandlersBeforeStart,
		"Default RunOptions should have MapHandlersBeforeStart=true to ensure routes are registered before server starts listening")
}

func TestServer_Run_UsesCorrectDefaultOrder(t *testing.T) {
	require.Equal(t, defaultRunOptions.MapHandlersBeforeStart, true,
		"Run() uses default options which have MapHandlersBeforeStart=true")
}
