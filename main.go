package main

import (
    "log"
    "os"
    "path/filepath"

    "github.com/fsnotify/fsnotify"
)

func main() {
    // Check if a directory path is provided as a command-line argument.
    if len(os.Args) < 2 {
        log.Fatalf("Usage: %s <directory-to-watch>", os.Args[0])
    }
    dirToWatch := os.Args[1]

    // Create a new file watcher.
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        log.Fatal("Error creating watcher:", err)
    }
    defer watcher.Close()

    // Start a goroutine to handle events.
    go func() {
        for {
            select {
            case event, ok := <-watcher.Events:
                if !ok {
                    return
                }
                // Log the event details.
                log.Printf("Event: %-15s Path: %s", event.Op, event.Name)
            case err, ok := <-watcher.Errors:
                if !ok {
                    return
                }
                log.Println("Error:", err)
            }
        }
    }()

    // Walk the directory recursively and add all subdirectories to the watcher.
    err = filepath.Walk(dirToWatch, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if info.IsDir() {
            log.Printf("Watching directory: %s", path)
            return watcher.Add(path)
        }
        return nil
    })

    if err != nil {
        log.Fatal("Error walking directory:", err)
    }

    log.Printf("Started watcher on directory: %s", dirToWatch)

    // Block main goroutine forever.
    <-make(chan struct{})
}
