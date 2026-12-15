package main

import "dagger/flutter-container/internal/dagger"

// androidBase builds the "android" stage on top of flutterBase: adds Android cmdline-tools,
// SDK packages from Flutter's packages.txt plus the platform and build-tools for
// androidVersion (what Gradle would otherwise download in every build), and runs
// flutter precache --android.
// When platform is empty, Dagger auto-detects the engine's native platform.
func androidBase(platform dagger.Platform, flutterVersion, androidVersion string) *dagger.Container {
	return flutterBase(platform, flutterVersion).
		WithEnvVariable("ANDROID_HOME", androidHome).
		WithEnvVariable("ANDROID_SDK_ROOT", androidHome).
		WithEnvVariable("PATH", androidHome+"/cmdline-tools/latest/bin:"+androidHome+"/platform-tools:"+
			flutterHome+"/bin:"+flutterHome+"/bin/cache/dart-sdk/bin:/root/.pub-cache/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin").
		WithExec([]string{"sh", "-c",
			// Latest Android cmdline-tools (sdkmanager is replaced by sdkmanagerLauncher below);
			// the SDK packages for AndroidVersion are installed explicitly below and in the
			// emulator stage.
			`wget -q https://dl.google.com/android/repository/commandlinetools-linux_latest.zip -O android-cmdline-tools.zip` +
				` && mkdir -p ` + androidHome + `/cmdline-tools/` +
				` && unzip -q android-cmdline-tools.zip -d ` + androidHome + `/cmdline-tools/` +
				` && mv ` + androidHome + `/cmdline-tools/cmdline-tools ` + androidHome + `/cmdline-tools/latest` +
				` && rm android-cmdline-tools.zip`,
		}).
		WithNewFile(androidHome+"/cmdline-tools/latest/bin/sdkmanager", sdkmanagerLauncher,
			dagger.ContainerWithNewFileOpts{Permissions: 0o755}).
		WithExec([]string{"sh", "-c",
			` yes | sdkmanager --licenses` +
				` && mkdir -p /root/.android` +
				` && touch /root/.android/repositories.cfg`,
		}).
		WithExec([]string{"sh", "-c",
			`sdkmanager --update` +
				// Install packages listed in Flutter's android_sdk/packages.txt for this version
				` && packages=$(curl -s https://raw.githubusercontent.com/flutter/flutter/refs/tags/` + flutterVersion + `/engine/src/flutter/tools/android_sdk/packages.txt | grep -E '(platforms|build-tools|platform-tools|ndk)$' | cut -d: -f1 | cut -d, -f1)` +
				` && yes | sdkmanager $packages ` + sdkPackages(androidVersion),
		}).
		WithExec([]string{"sh", "-c",
			`yes | flutter doctor --android-licenses` +
				` && flutter doctor` +
				` && flutter precache --android`,
		})
}

// sdkmanagerLauncher replaces bin/sdkmanager of the cmdline-tools. Since cmdline-tools
// 24.0 it is a shim around the new `android` CLI, which is shipped for linux x86-64
// only (exit 127 on arm64). The Java SdkManagerCli it used to start is still in lib/
// (sdklib/tools.sdklib.jar), so run that directly: same tool on both architectures.
const sdkmanagerLauncher = `#!/bin/sh
APP_HOME="$(cd "$(dirname "$0")/.." && pwd)"
CLASSPATH="$(find "$APP_HOME/lib" -name '*.jar' | sort | tr '\n' ':')"
exec java -Dcom.android.sdkmanager.toolsdir="$APP_HOME" -cp "$CLASSPATH" \
  com.android.sdklib.tool.sdkmanager.SdkManagerCli "$@"
`

// sdkPackages lists the SDK platform and build-tools for androidVersion and for
// defaultAndroidVersion. The latter is what the Flutter Gradle plugin compiles
// against (flutter.compileSdkVersion) regardless of the emulator API level, so
// it must be present even when androidVersion is overridden.
func sdkPackages(androidVersion string) string {
	versions := []string{defaultAndroidVersion}
	if androidVersion != defaultAndroidVersion {
		versions = append(versions, androidVersion)
	}
	var out string
	for _, v := range versions {
		out += ` "platforms;android-` + v + `" "build-tools;` + v + `.0.0"`
	}
	return out
}

// Android returns a container with the Flutter SDK and Android tools installed.
// When platform is not specified, the engine's native platform is used.
func (m *FlutterContainer) Android(
	// +optional
	platform dagger.Platform,
) *dagger.Container {
	return androidBase(platform, m.FlutterVersion, m.AndroidVersion)
}
