//go:build android

package android

/*
#include "android_jni_helpers.h"
#include <stdlib.h>

static int meui_media_open_audio(const char* uri) { return meui_call_bool_str("mediaOpenAudio", uri); }
static int meui_media_open_video(const char* uri) { return meui_call_bool_str("mediaOpenVideo", uri); }
static int meui_media_seek(const char* ms) { return meui_call_bool_str("mediaSeek", ms); }
static int meui_media_volume(const char* v) { return meui_call_bool_str("mediaVolume", v); }
static int meui_media_video_rect(const char* v) { return meui_call_bool_str("mediaSetVideoRect", v); }
static long meui_media_position(void) { return meui_call_long("mediaPosition"); }
static long meui_media_duration(void) { return meui_call_long("mediaDuration"); }
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/sixnineone/meui/platform"
)

type androidMediaPlayer struct{}

func (androidMedia) NewMediaPlayer() (platform.MediaPlayer, error) {
	return androidMediaPlayer{}, nil
}

func callBoolStr(name, arg string) int {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	carg := C.CString(arg)
	defer C.free(unsafe.Pointer(carg))
	return int(C.meui_call_bool_str(cname, carg))
}

func (androidMediaPlayer) Open(uri string, kind platform.MediaKind) error {
	if uri == "" {
		return fmt.Errorf("media: empty URI")
	}
	c := C.CString(uri)
	defer C.free(unsafe.Pointer(c))
	var r C.int
	if kind == platform.MediaVideo {
		r = C.meui_media_open_video(c)
	} else {
		r = C.meui_media_open_audio(c)
	}
	if r <= 0 {
		return fmt.Errorf("media: Android could not open %s", uri)
	}
	return nil
}

func (androidMediaPlayer) Play() error {
	if callBool("mediaPlay") <= 0 {
		return fmt.Errorf("media: play failed")
	}
	return nil
}

func (androidMediaPlayer) Pause() error {
	if callBool("mediaPause") <= 0 {
		return fmt.Errorf("media: pause failed")
	}
	return nil
}

func (androidMediaPlayer) Stop() error {
	if callBool("mediaStop") <= 0 {
		return fmt.Errorf("media: stop failed")
	}
	return nil
}

func (androidMediaPlayer) Seek(ms int64) error {
	c := C.CString(fmt.Sprintf("%d", ms))
	defer C.free(unsafe.Pointer(c))
	if C.meui_media_seek(c) <= 0 {
		return fmt.Errorf("media: seek failed")
	}
	return nil
}

func (androidMediaPlayer) Position() int64 {
	n := int64(C.meui_media_position())
	if n < 0 {
		return 0
	}
	return n
}

func (androidMediaPlayer) Duration() int64 {
	n := int64(C.meui_media_duration())
	if n < 0 {
		return 0
	}
	return n
}

func (androidMediaPlayer) Playing() bool   { return callBool("mediaPlaying") > 0 }
func (androidMediaPlayer) Prepared() bool  { return callBool("mediaPrepared") > 0 }
func (androidMediaPlayer) Completed() bool { return callBool("mediaCompleted") > 0 }
func (androidMediaPlayer) Error() string {
	if callBool("mediaError") > 0 {
		return "media: platform reported a playback error"
	}
	return ""
}

func (androidMediaPlayer) SetVolume(v float32) error {
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	c := C.CString(fmt.Sprintf("%.3f", v))
	defer C.free(unsafe.Pointer(c))
	if C.meui_media_volume(c) <= 0 {
		return fmt.Errorf("media: volume failed")
	}
	return nil
}

func (androidMediaPlayer) SetVideoRect(x, y, w, h float32) error {
	c := C.CString(fmt.Sprintf("%.5f,%.5f,%.5f,%.5f", x, y, w, h))
	defer C.free(unsafe.Pointer(c))
	if C.meui_media_video_rect(c) <= 0 {
		return fmt.Errorf("media: video rect failed")
	}
	return nil
}

func (androidMediaPlayer) Close() error {
	callBool("mediaClose")
	return nil
}
