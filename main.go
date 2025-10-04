package main

import (
	"caching-proxy/internal"
	"flag"
	"fmt"
	"os"
)

func main() {
   // Define command-line flags
    port := flag.Int("port", 3000, "Port on which the caching proxy server will run")
    origin := flag.String("origin", "", "URL of the server to which requests will be forwarded")
    clearCache := flag.Bool("clear-cache", false, "Clear the cache")
    
    // Parse the flags
    flag.Parse()

    // Handle clear cache command
    if *clearCache {
        err := internal.ClearCache()
        if err != nil {
            fmt.Printf("Error clearing cache: %v\n", err)
            os.Exit(1)
        }
        fmt.Println("Cache cleared successfully")
        return
    }

    // Validate required flags
    if *origin == "" {
        fmt.Println("Usage: caching-proxy --port <number> --origin <url>")
        fmt.Println("       caching-proxy --clear-cache")
        fmt.Println("Example: caching-proxy --port 3000 --origin http://dummyjson.com")
        os.Exit(1)
    }

    fmt.Printf("Starting Caching Proxy Server on port %d, proxying to %s...\n", *port, *origin)
    internal.Initialize(*port, *origin)
}
