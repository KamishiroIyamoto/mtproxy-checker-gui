<div align="center" style="margin-bottom: 15px;">
  <a href="https://github.com/KamishiroIyamoto/mtproxy-checker-gui"><img src="./assets/icon-256.png" width="256" height="auto"></a>
</div>

# MTProxy Checker GUI

[![Clones](https://img.shields.io/badge/dynamic/json?url=https://raw.githubusercontent.com/KamishiroIyamoto/mtproxy-checker-gui/badges/clones.json&query=$.total_short&label=Clones&logo=github&logoColor=white)](https://github.com/KamishiroIyamoto/mtproxy-checker-gui)
[![Views](https://img.shields.io/badge/dynamic/json?url=https://raw.githubusercontent.com/KamishiroIyamoto/mtproxy-checker-gui/badges/views.json&query=$.total_short&label=Views&logo=github&logoColor=white)](https://github.com/KamishiroIyamoto/mtproxy-checker-gui)
[![Build Status](https://img.shields.io/github/actions/workflow/status/KamishiroIyamoto/mtproxy-checker-gui/release.yml?label=build&logo=github&logoColor=white)](https://github.com/KamishiroIyamoto/mtproxy-checker-gui/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/KamishiroIyamoto/mtproxy-checker-gui?logo=github&logoColor=white&color=blue&label=Release)](https://github.com/KamishiroIyamoto/mtproxy-checker-gui/releases)
[![License](https://img.shields.io/github/license/KamishiroIyamoto/mtproxy-checker-gui?logo=github&logoColor=white&color=blue&label=License)](https://github.com/KamishiroIyamoto/mtproxy-checker-gui/blob/main/LICENSE)

A Go application that checks which MTProto proxies in a list actually work. It performs a real MTProto handshake through each proxy using [gotd/td](https://github.com/gotd/td), so a proxy is reported as working only if it can relay a real Telegram request. The same engine powers both the [**CLI**](https://github.com/KamishiroIyamoto/mtproxy-checker) and this GUI - see [**MTProxy Checker Core**](https://github.com/KamishiroIyamoto/mtproxy-checker-core).

---

## Features

- Works on **Linux**, **macOS**, **Windows**, **Android**, and **iOS/iPadOS**
- Real MTProto handshake, not just a TCP port check
- Three modes in tabs:
  - **Auto list** - downloads the public [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto) list and checks every proxy
  - **List from file** - pick a local file with one proxy per line
  - **Single proxy** - check one URL
- Accepts proxy URLs in `t.me/proxy`, `tg://proxy`, `mtproxy://`, and bare query-string form
- Sort by latency, copy all or only selected proxies, save results to a file
- Background update check with a banner - download the new release from the GUI or open the release page
- Cancel at any time: the run stops, already-found proxies are kept

---

## Installation

Grab the latest version from the [**Releases**](https://github.com/KamishiroIyamoto/mtproxy-checker-gui/releases) page.

In the commands below, replace `X.Y.Z` with the version number (without the leading `v`) and pick `amd64` (Intel/AMD) or `arm64` (ARM) to match your machine.

| Platform / format | Release file |
|---|---|
| Homebrew (macOS) | see the [macOS](#macos) section |
| macOS DMG | `mtproxy-checker-gui_X.Y.Z_darwin_<arch>.dmg` |
| macOS archive | `mtproxy-checker-gui_X.Y.Z_darwin_<arch>.tar.gz` |
| Linux archive | `mtproxy-checker-gui_X.Y.Z_linux_<arch>.tar.gz` |
| Debian / Ubuntu | `mtproxy-checker-gui_X.Y.Z_linux_<arch>.deb` |
| Fedora / RHEL / openSUSE | `mtproxy-checker-gui_X.Y.Z_linux_<arch>.rpm` |
| Flatpak | `mtproxy-checker-gui_X.Y.Z_linux_<arch>.flatpak` |
| AppImage | `mtproxy-checker-gui_X.Y.Z_linux_<arch>.AppImage` |
| Windows ZIP | `mtproxy-checker-gui_X.Y.Z_windows_<arch>.zip` |
| Windows MSIX | `mtproxy-checker-gui_X.Y.Z_windows_<arch>.msix` |
| Android APK | `mtproxy-checker-gui_X.Y.Z_android_arm64.apk` |
| iOS/iPadOS IPA | `mtproxy-checker-gui_X.Y.Z_ios_arm64.ipa` |

None of the builds are code-signed. See the per-platform notes below.

### Linux

#### Debian / Ubuntu / Linux Mint / Pop!_OS (`.deb`)

```bash
sudo apt install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.deb
```

#### Fedora / RHEL / CentOS Stream / Rocky / AlmaLinux / openSUSE (`.rpm`)

```bash
sudo dnf install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.rpm
# or:
sudo zypper install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.rpm
```

#### Flatpak (any Linux desktop)

```bash
flatpak install --user ./mtproxy-checker-gui_X.Y.Z_linux_amd64.flatpak
flatpak run io.github.KamishiroIyamoto.mtproxy-checker-gui
```

#### AppImage (portable)

```bash
chmod +x mtproxy-checker-gui_X.Y.Z_linux_amd64.AppImage
./mtproxy-checker-gui_X.Y.Z_linux_amd64.AppImage
```

#### Generic archive (`.tar.gz`)

```bash
tar -xzf mtproxy-checker-gui_X.Y.Z_linux_amd64.tar.gz
sudo install -m 755 mtproxy-checker-gui /usr/local/bin/
```

### macOS

#### DMG (recommended)

Download `mtproxy-checker-gui_X.Y.Z_darwin_arm64.dmg` (Apple Silicon) or `..._darwin_amd64.dmg` (Intel), open it, and drag **MTProxy Checker** into **Applications**.

The app is not signed or notarized by Apple, so Gatekeeper will refuse to launch it on first open. To allow it:

```bash
xattr -dr com.apple.quarantine "/Applications/MTProxy Checker.app"
```

Or right-click the app → **Open** → **Open** in the dialog that appears (macOS remembers your choice).

#### Homebrew

If you use the tap, install with:

```bash
brew trust --cask KamishiroIyamoto/tap/mtproxy-checker-gui
brew install --cask KamishiroIyamoto/tap/mtproxy-checker-gui
```

The cask removes the quarantine flag on install, so Gatekeeper does not block the binary.

> **Heads-up:** Homebrew plans to stop serving unsigned casks in September 2026. The GUI cask works today thanks to the `postflight` step, but a signed build will be required long-term. If the cask ever refuses to install, use the DMG.

#### Archive (`.tar.gz`)

```bash
tar -xzf mtproxy-checker-gui_X.Y.Z_darwin_arm64.tar.gz
sudo install -m 755 mtproxy-checker-gui /usr/local/bin/
```

Note that the archive only contains the binary - no `.app` bundle, no Dock icon, no Launchpad entry. Use the DMG if you want a proper app.

### Windows

#### ZIP archive (recommended)

Download `mtproxy-checker-gui_X.Y.Z_windows_<arch>.zip`, unzip it anywhere, and run `mtproxy-checker-gui.exe`.

#### MSIX package

Download `mtproxy-checker-gui_X.Y.Z_windows_<arch>.msix`, open PowerShell and run:

```powershell
Add-AppxPackage .\mtproxy-checker-gui_X.Y.Z_windows_<arch>.msix
```

The package is not signed, so Windows may refuse to install it unless you enable developer mode or trust the publisher certificate. If the installation fails, use the ZIP archive instead.

### Android

Download `mtproxy-checker-gui_X.Y.Z_android_arm64.apk`, then open it on your device.

You will need to allow installation from unknown sources (Settings → Apps → Special access → Install unknown apps → pick your file manager or browser).

The APK is debug-signed, so it installs as a regular app but Google Play Protect may warn about it. It works on GrapheneOS without Google Play Services.

### iOS / iPadOS

The current `.ipa` is intended for hobbyist testing only and it is **unsigned** and cannot be installed directly. You need one of:

- **AltStore**, **SideStore**, **Sideloadly** or **TrollStore** - sideloading with your own Apple ID
- **Xcode** - drag the `.ipa` onto your device in **Window → Devices and Simulators**

---

## Usage

The app has three tabs.

### Auto list

Downloads a fresh proxy list from [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto) and checks every proxy in it.

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/Screenshot Default.jpg" width="720" height="auto">
</div>

1. Leave the default URL or replace it with any raw text file containing one proxy per line.
2. Toggle **Lightweight check** if you want a faster, less strict run.
3. Press **Check**. The button turns into **Stop**, a spinner and a timer appear, and the list is checked in parallel.
4. After the run finishes, working proxies are shown in a sortable table with their latency.

### List from file

Same as Auto list, but reads proxies from a file you pick with **Browse…**.

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/Screenshot Local list.jpg" width="720" height="auto">
</div>

The file must contain one proxy per line. Lines starting with `#` and empty lines are ignored.

### Single proxy

Checks exactly one proxy. 

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/Screenshot Single.jpg" width="720" height="auto">
</div>

Paste a URL in any supported format, press **Check**, and wait for the result:

- ✅ **Working - handshake …** (lightweight) or **Working - median ping …** (deep)
- ❌ **Not working**
- ⏹ **Stopped** - if you pressed **Stop**

Press **Stop** at any time to cancel. The button turns back into **Check** when the run finishes or is stopped.

### Supported proxy URL formats

Every mode accepts all of these:

```
https://t.me/proxy?server=1.2.3.4&port=443&secret=...
tg://proxy?server=1.2.3.4&port=443&secret=...
mtproxy://server=1.2.3.4&port=443&secret=...
server=1.2.3.4&port=443&secret=...
```

The `secret` may be hex, URL-safe base64 with padding, or URL-safe base64 without padding.

### Working with results

- **Copy all** - copies every working proxy to the clipboard, one per line
- **Click rows** - highlights them; click again to un-highlight
- **Ctrl+C** (or **Cmd+C** on macOS) - copies only the highlighted proxies
- **Copy selected** - same as Ctrl+C, but as a button
- **Clear** - un-highlights everything
- **Save…** - writes the working proxies to a file you choose

### Updating

When a new release is available, a banner appears at the bottom of the window:

> Version X.Y.Z is available (you have A.B.C).

Press **Download** to save the new build into your **Downloads** folder, then install it the same way you installed the current version. Press **Release page** to open the GitHub releases in your browser. Press **Later** to dismiss the banner.

The GUI does not update itself in place - replacing a running `.app`/`.exe` is unreliable and, depending on where you installed the app, may require root.

---

## Uninstall

| Installed from | Remove with |
|---|---|
| Homebrew | `brew uninstall --cask mtproxy-checker-gui` |
| DMG on macOS | drag **MTProxy Checker** from Applications to Trash |
| `.deb` | `sudo apt remove mtproxy-checker-gui` |
| `.rpm` (Fedora/RHEL) | `sudo dnf remove mtproxy-checker-gui` |
| `.rpm` (openSUSE) | `sudo zypper remove mtproxy-checker-gui` |
| Flatpak | `flatpak uninstall io.github.KamishiroIyamoto.mtproxy-checker-gui` |
| AppImage | delete the `.AppImage` file |
| Windows ZIP | delete `mtproxy-checker-gui.exe` |
| MSIX | `Get-AppxPackage *MtproxyCheckerGui* \| Remove-AppxPackage` |
| Android | long-press the app icon → Uninstall |
| iOS | long-press the app icon → Remove App |

---

## License

MIT
