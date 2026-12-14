# meui-android

Android platform code for MeUI, separate from the SDL/OpenGL adapter.

```text
java/dev/meui/platform/
├── MeuiActivity.java
├── MeuiFileProvider.java
└── MeuiLocationService.java
```

The Java package is `dev.meui.platform`; the JNI symbols are exported by
`meui-gl`. The module owns the Android host surface plus the Go/JNI services
used by `meui-mobile`: lifecycle, permissions, connectivity, share,
notifications, location, file access, secure storage, sensors, haptics and
media/camera.

`meui apk` (from `meui-cli`) locates this module through the project's `go.mod`
and compiles every `.java` file under `java/`.

## System bars

The activity hides the default action bar and sets transparent system-bar
colors, so the system bars render over the app's own edge-to-edge paint
instead of a platform dark band. `setEdgeToEdge` shows the bars as well.

## Media

Streaming audio (MediaPlayer) and video (VideoView) backends back the
`platform.MediaPlayer` seam.
