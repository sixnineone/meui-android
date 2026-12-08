//go:build android

package android

/*
#include "android_jni_helpers.h"
#include <stdlib.h>
#include <string.h>

static int meui_android_accessibility_enabled(void) {
	return meui_call_bool("accessibilityEnabled");
}

static int meui_android_announce(const char* message) {
	return meui_call_bool_str("announce", message);
}

static int meui_android_set_accessibility_nodes(const char* data) {
	return meui_call_bool_str("setAccessibilityNodes", data);
}

static char* meui_a11y_jstring_dup(JNIEnv* env, jstring s) {
	if (env == NULL || s == NULL) return NULL;
	const char* c = (*env)->GetStringUTFChars(env, s, NULL);
	if (c == NULL) return NULL;
	char* out = strdup(c);
	(*env)->ReleaseStringUTFChars(env, s, c);
	return out;
}
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/sixnineone/meui/platform"
)

type androidAccessibility struct{}

type a11yBroker struct {
	mu      sync.Mutex
	subs    map[int]func(string)
	actions map[int]func(string, platform.AccessibilityAction)
	next    int
}

var androidA11y = &a11yBroker{subs: map[int]func(string){}, actions: map[int]func(string, platform.AccessibilityAction){}}

func (b *a11yBroker) OnAction(fn func(string)) func() {
	if fn == nil {
		return func() {}
	}
	b.mu.Lock()
	id := b.next
	b.next++
	b.subs[id] = fn
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.subs, id)
		b.mu.Unlock()
	}
}

func (b *a11yBroker) deliver(id string) {
	b.mu.Lock()
	subs := make([]func(string), 0, len(b.subs))
	for _, fn := range b.subs {
		subs = append(subs, fn)
	}
	b.mu.Unlock()
	for _, fn := range subs {
		fn(id)
	}
}

func (b *a11yBroker) OnActionWithDetails(action func(string, platform.AccessibilityAction)) func() {
	if action == nil {
		return func() {}
	}
	b.mu.Lock()
	id := b.next
	b.next++
	b.actions[id] = action
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.actions, id)
		b.mu.Unlock()
	}
}

func (b *a11yBroker) deliverAction(id string, action platform.AccessibilityAction) {
	b.mu.Lock()
	subs := make([]func(string, platform.AccessibilityAction), 0, len(b.actions))
	for _, fn := range b.actions {
		subs = append(subs, fn)
	}
	b.mu.Unlock()
	for _, fn := range subs {
		fn(id, action)
	}
}

func (androidAccessibility) Enabled() bool { return jniBool(callBool("accessibilityEnabled")) }

func (androidAccessibility) Announce(message string) error {
	cs := C.CString(message)
	defer C.free(unsafe.Pointer(cs))
	if !jniBool(int(C.meui_android_announce(cs))) {
		return fmt.Errorf("accessibility: Android could not announce the message")
	}
	return nil
}

func (androidAccessibility) SetNodes(nodes []platform.AccessibilityNode) error {
	cs := C.CString(platform.EncodeAccessibilityNodes(nodes))
	defer C.free(unsafe.Pointer(cs))
	if !jniBool(int(C.meui_android_set_accessibility_nodes(cs))) {
		return fmt.Errorf("accessibility: Android could not set the virtual tree")
	}
	return nil
}

func (androidAccessibility) OnAction(fn func(string)) func() { return androidA11y.OnAction(fn) }

func (androidAccessibility) OnAccessibilityAction(fn func(string, platform.AccessibilityAction)) func() {
	return androidA11y.OnActionWithDetails(fn)
}

//export Java_dev_meui_platform_MeuiActivity_nativeAccessibilityAction
func Java_dev_meui_platform_MeuiActivity_nativeAccessibilityAction(env *C.JNIEnv, clazz C.jclass, id C.jstring, actionName C.jstring) {
	if id == 0 {
		return
	}
	p := C.meui_a11y_jstring_dup(env, id)
	if p == nil {
		return
	}
	s := C.GoString(p)
	C.free(unsafe.Pointer(p))
	action := platform.AccessibilityActivate
	if actionName != 0 {
		if ap := C.meui_a11y_jstring_dup(env, actionName); ap != nil {
			switch C.GoString(ap) {
			case "focus":
				action = platform.AccessibilityFocus
			case "scroll":
				action = platform.AccessibilityScroll
			}
			C.free(unsafe.Pointer(ap))
		}
	}
	platform.InvokeTask(func() {
		// The legacy callback has no action parameter, so it only makes sense
		// for activation. Firing it for focus/scroll would activate controls
		// the screen reader only moved focus to.
		if action == platform.AccessibilityActivate {
			androidA11y.deliver(s)
		}
		androidA11y.deliverAction(s, action)
	})
}

func (a *App) Accessibility() (platform.Accessibility, bool) { return androidAccessibility{}, true }
