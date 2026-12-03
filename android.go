// Package android provides the Android platform implementation for MeUI.
//
// App embeds the SDL3 window/display adapter and overrides the services that
// need JNI: files, permissions, connectivity, sharing, notifications, location,
// biometrics, secure storage, screen control, sensors, haptics, media, audio,
// accessibility, deep links and the native handle.
package android

import "github.com/sixnineone/meui-gl/sdl3"

// App is the Android platform backend. Base window/display/application methods
// come from the embedded SDL3 adapter; the Android service methods live in this
// package.
type App struct {
	*sdl3.App
}

// NewApp constructs the Android backend.
func NewApp() *App { return &App{App: sdl3.NewApp()} }
