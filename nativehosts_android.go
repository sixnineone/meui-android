//go:build android

package android

/*
#include "android_jni_helpers.h"
#include <stdlib.h>

static int meui_native_open(const char* cls) { return meui_call_bool_str("nativeOpen", cls); }
static int meui_native_rect(const char* v) { return meui_call_bool_str("nativeSetRect", v); }
static int meui_native_close(void) { return meui_call_bool("nativeClose"); }
static const char* meui_native_error(void) { return meui_call_str("nativeError"); }
static int meui_cam_start(int facing) { return meui_call_bool_int("camStart", facing); }
static int meui_cam_rect(const char* v) { return meui_call_bool_str("camSetRect", v); }
static int meui_cam_stop(void) { return meui_call_bool("camStop"); }
static const char* meui_cam_error(void) { return meui_call_str("camError"); }
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/sixnineone/meui/platform"
)

// androidNativeViewHost implements platform.NativeViewHost over the
// Java reflection host in MeuiActivity (PLUG-2).
type androidNativeViewHost struct{}

// NativeView returns the platform generic native-view host (PLUG-2).
func (a *App) NativeView() (platform.NativeViewHost, bool) { return androidNativeViewHost{}, true }

func (androidNativeViewHost) Open(className string) error {
	if className == "" {
		return fmt.Errorf("nativeview: empty class name")
	}
	c := C.CString(className)
	defer C.free(unsafe.Pointer(c))
	if C.meui_native_open(c) <= 0 {
		return fmt.Errorf("nativeview: open failed")
	}
	return nil
}

func (androidNativeViewHost) SetRect(x, y, w, h float32) error {
	c := C.CString(fmt.Sprintf("%.5f,%.5f,%.5f,%.5f", x, y, w, h))
	defer C.free(unsafe.Pointer(c))
	if C.meui_native_rect(c) <= 0 {
		return fmt.Errorf("nativeview: set rect failed")
	}
	return nil
}

// Error implements platform.NativeViewErrorHost (async open failures).
func (androidNativeViewHost) Error() string {
	c := C.meui_native_error()
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}

func (androidNativeViewHost) Close() error {
	C.meui_native_close()
	return nil
}

// androidCameraHost implements platform.CameraHost over the Java
// camera2 TextureView preview in MeuiActivity (PLUG-2).
type androidCameraHost struct{}

// Camera returns the platform camera-preview host (PLUG-2).
func (a *App) Camera() (platform.CameraHost, bool) { return androidCameraHost{}, true }

func (androidCameraHost) Start(facing platform.CameraFacing) error {
	if C.meui_cam_start(C.int(facing)) <= 0 {
		return fmt.Errorf("camera: start failed")
	}
	return nil
}

func (androidCameraHost) SetRect(x, y, w, h float32) error {
	c := C.CString(fmt.Sprintf("%.5f,%.5f,%.5f,%.5f", x, y, w, h))
	defer C.free(unsafe.Pointer(c))
	if C.meui_cam_rect(c) <= 0 {
		return fmt.Errorf("camera: set rect failed")
	}
	return nil
}

// Error implements platform.NativeViewErrorHost shape for camera
// failures (widgets check it where useful).
func (androidCameraHost) Error() string {
	c := C.meui_cam_error()
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}

func (androidCameraHost) Stop() error {
	C.meui_cam_stop()
	return nil
}
