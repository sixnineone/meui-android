//go:build android

package android

/*
#include "android_jni_helpers.h"
#include <stdlib.h>

static int meui_web_open(const char* url) { return meui_call_bool_str("webOpen", url); }
static int meui_web_rect(const char* v) { return meui_call_bool_str("webSetRect", v); }
static int meui_web_eval(const char* js) { return meui_call_bool_str("webEval", js); }
static int meui_web_close(void) { return meui_call_bool("webClose"); }
static int meui_web_loaded(void) { return meui_call_bool("webLoaded"); }
static int meui_web_cangoback(void) { return meui_call_bool("webCanGoBack"); }
static int meui_web_goback(void) { return meui_call_bool("webGoBack"); }
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/sixnineone/meui/platform"
)

// androidWebViewHost implements platform.WebViewHost over the Java
// WebView in MeuiActivity (PLUG-2). Coordinates are normalized
// fractions of the decor view, matching the video surface contract.
type androidWebViewHost struct{}

// WebView returns the platform web-view host (PLUG-2 service accessor,
// mirroring Media()/Connectivity()).
func (a *App) WebView() (platform.WebViewHost, bool) { return androidWebViewHost{}, true }

func (androidWebViewHost) Open(url string) error {
	if url == "" {
		return fmt.Errorf("webview: empty URL")
	}
	c := C.CString(url)
	defer C.free(unsafe.Pointer(c))
	if C.meui_web_open(c) <= 0 {
		return fmt.Errorf("webview: open failed")
	}
	return nil
}

func (androidWebViewHost) SetRect(x, y, w, h float32) error {
	c := C.CString(fmt.Sprintf("%.5f,%.5f,%.5f,%.5f", x, y, w, h))
	defer C.free(unsafe.Pointer(c))
	if C.meui_web_rect(c) <= 0 {
		return fmt.Errorf("webview: set rect failed")
	}
	return nil
}

func (androidWebViewHost) Eval(js string) error {
	c := C.CString(js)
	defer C.free(unsafe.Pointer(c))
	if C.meui_web_eval(c) <= 0 {
		return fmt.Errorf("webview: eval failed")
	}
	return nil
}

func (androidWebViewHost) Loaded() bool { return C.meui_web_loaded() > 0 }

func (androidWebViewHost) CanGoBack() bool { return C.meui_web_cangoback() > 0 }

func (androidWebViewHost) GoBack() error {
	if C.meui_web_goback() <= 0 {
		return fmt.Errorf("webview: no webview to go back in")
	}
	return nil
}

func (androidWebViewHost) Close() error {
	C.meui_web_close()
	return nil
}
