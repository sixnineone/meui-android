# meui-android

Android platform code for MeUI, separated from the SDL/OpenGL adapter.

```text
java/dev/meui/platform/
├── MeuiActivity.java
├── MeuiFileProvider.java
└── MeuiLocationService.java
```

The package is still `dev.meui.platform` during the migration; the
rename to `dev.meui.platform` is a follow-up because it changes the exported JNI
symbols in `meui-gl`.

`meui apk` (from `meui-cli`) locates this module through the project's `go.mod`
and compiles every `.java` file under `java/`.
