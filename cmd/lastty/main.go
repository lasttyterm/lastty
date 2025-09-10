package main

import (
	"log"
	"time"

	"github.com/t0nylombardi/lastty/internal/renderer"
)

func main() {
	ctx, err := renderer.NewOpenGLContext(800, 600, "Lastty Terminal")
	if err != nil {
		log.Fatalln("Failed to create OpenGL context:", err)
	}
	defer ctx.Destroy()

	for !ctx.ShouldClose() {
		// Here we'll later clear buffers and render
		ctx.SwapBuffers()
		ctx.PollEvents()
		time.Sleep(16 * time.Millisecond) // ~60 FPS
	}
}
