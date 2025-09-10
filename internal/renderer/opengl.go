package renderer

import (
    "fmt"
    "runtime"

    "github.com/go-gl/gl/v4.1-core/gl"
    "github.com/go-gl/glfw/v3.3/glfw"
)

type OpenGLContext struct {
    window *glfw.Window
}

// Ensure OpenGL calls happen on main thread
func init() {
    runtime.LockOSThread()
}

func NewOpenGLContext(width, height int, title string) (*OpenGLContext, error) {
    if err := glfw.Init(); err != nil {
        return nil, fmt.Errorf("failed to initialize glfw: %w", err)
    }

    // Request OpenGL 4.1 Core Profile
    glfw.WindowHint(glfw.ContextVersionMajor, 4)
    glfw.WindowHint(glfw.ContextVersionMinor, 1)
    glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
    glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True) // for macOS

    window, err := glfw.CreateWindow(width, height, title, nil, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create window: %w", err)
    }

    window.MakeContextCurrent()

    if err := gl.Init(); err != nil {
        return nil, fmt.Errorf("failed to initialize gl: %w", err)
    }

    version := gl.GoStr(gl.GetString(gl.VERSION))
    fmt.Println("OpenGL version:", version)

    return &OpenGLContext{window: window}, nil
}

func (ctx *OpenGLContext) ShouldClose() bool {
    return ctx.window.ShouldClose()
}

func (ctx *OpenGLContext) SwapBuffers() {
    ctx.window.SwapBuffers()
}

func (ctx *OpenGLContext) PollEvents() {
    glfw.PollEvents()
}

func (ctx *OpenGLContext) Destroy() {
    ctx.window.Destroy()
    glfw.Terminate()
}
