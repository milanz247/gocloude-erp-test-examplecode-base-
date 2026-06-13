package server

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"

	// Greeting Module
	greetingHttp "go-cloud-erp/internal/modules/greeting/delivery/http"
	greetingRepo "go-cloud-erp/internal/modules/greeting/repository"
	greetingUsecase "go-cloud-erp/internal/modules/greeting/usecase"

	// Store Module
	storeHttp "go-cloud-erp/internal/modules/store/delivery/http"
	storeRepo "go-cloud-erp/internal/modules/store/repository"
	storeUsecase "go-cloud-erp/internal/modules/store/usecase"
)

// SetupRoutes wires all module dependencies and registers HTTP routes.
func (s *Server) SetupRoutes(nextFS embed.FS) {
	// 1. Embedded UI filesystem සකසා ගැනීම
	publicFS, err := fs.Sub(nextFS, "ui/out")
	if err != nil {
		panic("failed to load embedded next.js static filesystem: " + err.Error())
	}

	// ── DEPENDENCY INJECTION WIRING ────────────────────────────────────────
	
	// 2a. Greeting Module (In-Memory)
	gRepo := greetingRepo.NewMemoryGreetingRepository()
	gUsecase := greetingUsecase.NewGreetingUsecase(gRepo)
	gHandler := greetingHttp.NewGreetingHandler(gUsecase)

	// 2b. Store Module (MySQL-backed)
	sRepo := storeRepo.NewMySQLStoreRepository(s.db)
	sUsecase := storeUsecase.NewStoreUsecase(sRepo)
	sHandler := storeHttp.NewStoreHandler(sUsecase)

	// ── API ROUTES ─────────────────────────────────────────────────────────
	api := s.router.Group("/api/v1")
	{
		greetingHttp.MapGreetingRoutes(api, gHandler)
		storeHttp.MapStoreRoutes(api, sHandler)
	}

	// ── STATIC FRONTEND & SPA FALLBACK (Direct Byte Rendering - 100% Redirect Free)
	s.router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// 1. ප්‍රධාන පිටුව (Root) ඉල්ලන විට සෘජුවම index.html හි Bytes කියවා 200 OK එකක් ලෙස යැවීම
		if path == "/" || path == "" {
			data, err := fs.ReadFile(publicFS, "index.html")
			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read index.html: %v", err)
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", data)
			return
		}

		// 2. වෙනත් ගොනුවක් (CSS, JS, Images) ඉල්ලුම් කරන්නේ නම් එය serve කිරීම
		file, err := publicFS.Open(path[1:])
		if err == nil {
			defer file.Close()
			stat, err := file.Stat()
			// ෆෝල්ඩරයක් නොව සැබෑ ගොනුවක් (Regular file) නම් පමණක් එය FileServer එකෙන් ලබා දීම
			if err == nil && !stat.IsDir() {
				c.FileFromFS(path[1:], http.FS(publicFS))
				return
			}
		}

		// 3. SPA Routing Fallback (e.g., /stores/ වැනි routes) -> සෘජුවම index.html bytes යැවීම
		data, err := fs.ReadFile(publicFS, "index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "Fallback index.html missing")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
}