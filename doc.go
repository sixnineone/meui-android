// Package android is the Android platform module for MeUI.
//
// The Java sources in java/ provide the SDLActivity subclass, camera file
// provider and background-location foreground service. The Go JNI bridge still
// lives in meui-gl during the transition; this module owns the Java and will
// eventually own the Go platform implementations too.
package android
