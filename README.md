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

Current release: v0.2.2.

Recent changes:

- **System bars visible by default** (v0.2.1+): the activity hides the
  default action bar and sets transparent bar colors, and `setEdgeToEdge`
  also shows the bars — no more hidden-chrome dark band above content.
- Streaming MediaPlayer/VideoView backend (v0.2.0).
