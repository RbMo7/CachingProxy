package internal

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"

	"github.com/go-chi/chi/v5"
)

type Cache struct {
	mu   sync.RWMutex
	data map[string][]byte
}

var globalCache *Cache

func NewCache() *Cache {
	return &Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, exists := c.data[key]
	return val, exists
}

func (c *Cache) Set(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string][]byte)
}

func ClearCache() error {
	if globalCache != nil {
		globalCache.Clear()
	}

	// Also clear any persistent cache files if they exist
	cacheDir := "./cache"
	if _, err := os.Stat(cacheDir); err == nil {
		return os.RemoveAll(cacheDir)
	}

	return nil
}

func Initialize(port int, targetURL string) {
	globalCache = NewCache()
	target, err := url.Parse(targetURL)

	if err != nil {
		panic(fmt.Sprintf("Failed to parse target URL: %v", err))
	}

	r := chi.NewRouter()

	// Catch-all route to handle all incoming requests
	r.HandleFunc("/*", func(w http.ResponseWriter, req *http.Request) {
		cacheKey := req.Method + ":" + req.URL.String()

		// Check cache first
		if cachedResponse, exists := globalCache.Get(cacheKey); exists {
			w.Header().Set("X-Cache", "HIT")
			w.Write(cachedResponse)
			return
		}

		// Forward request to target server
		proxyURL := target.Scheme + "://" + target.Host + req.URL.Path
		if req.URL.RawQuery != "" {
			proxyURL += "?" + req.URL.RawQuery
		}

		proxyReq, err := http.NewRequest(req.Method, proxyURL, req.Body)
		if err != nil {
			http.Error(w, "Error creating proxy request", http.StatusInternalServerError)
			return
		}

		// Copy headers
		for key, values := range req.Header {
			for _, value := range values {
				proxyReq.Header.Add(key, value)
			}
		}

		// Make the request
		client := &http.Client{}
		resp, err := client.Do(proxyReq)
		if err != nil {
			http.Error(w, "Error forwarding request", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Error reading response", http.StatusInternalServerError)
			return
		}

		// Cache the response (only cache GET requests with 200 status)
		if req.Method == "GET" && resp.StatusCode == 200 {
			globalCache.Set(cacheKey, body)
		}

		// Copy response headers
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		// Set cache status header
		w.Header().Set("X-Cache", "MISS")

		// Write status code and body
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	})

	fmt.Printf("Starting caching proxy server on port %d, proxying to %s\n", port, targetURL)
	http.ListenAndServe(fmt.Sprintf(":%d", port), r)
}
