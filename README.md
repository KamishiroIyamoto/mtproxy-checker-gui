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
- Two tabs:
  - **Check list** - check every proxy from a URL (default: the public [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto) list) or from a local file
  - **Single proxy** - check one URL
- **Light / Dark / System** theme switcher
- Accepts proxy URLs in `t.me/proxy`, `tg://proxy`, `mtproxy://`, and bare query-string form
- Sort by latency, copy all or only selected proxies, save results to a file
- Background update check with a banner
- Cancel at any time: the run stops, already-found proxies are kept

---

## Installation

Grab the latest version from the [**Releases**](https://github.com/KamishiroIyamoto/mtproxy-checker-gui/releases) page.

Every release also ships a **`SHA256SUMS`** file listing the SHA-256 of each artifact. To verify a download:

```bash
sha256sum -c SHA256SUMS --ignore-missing
# on macOS use:
shasum -a 256 -c SHA256SUMS --ignore-missing
```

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
| Checksums | `SHA256SUMS` |

None of the builds are code-signed. See the per-platform notes below.

### Linux

#### Debian / Ubuntu / Linux Mint / Pop!_OS (`.deb`)

```bash
sudo apt install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.deb
```

#### Fedora / RHEL / CentOS / Rocky / AlmaLinux / openSUSE (`.rpm`)

```bash
sudo dnf install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.rpm
# or:
sudo zypper install ./mtproxy-checker-gui_X.Y.Z_linux_amd64.rpm
```

#### Flatpak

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

The app has two tabs.

### Check list

Check every proxy from a URL or from a local file. Pick the source with the **URL** / **File** radio at the top.

- **URL** - downloads a fresh proxy list from the given URL. The default is [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto), but any raw text file with one proxy per line works too.
- **File** - reads proxies from a file you pick with **Browse…**. One proxy per line; lines starting with `#` and empty lines are ignored.

**URL mode** (default):

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/Screenshot%20Default.jpg" width="720" height="auto">
</div>

**File mode**:

1. Choose **URL** or **File** and fill in the URL or file path.
2. Toggle **Lightweight check** if you want a faster, less strict run.
3. Press **Check**. The button turns into **Stop**, a spinner and a timer appear, and the list is checked in parallel.
4. After the run finishes, working proxies are shown in a sortable table with their latency.

### Single proxy

Checks exactly one proxy.

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/Screenshot%20Single.jpg" width="720" height="auto">
</div>

Paste a URL in any supported format, press **Check**, and wait for the result:

- ✅ **Working - handshake …** (lightweight) or **Working - median ping …** (deep)
- ❌ **Not working**
- ⏹ **Stopped** - if you pressed **Stop**

Press **Stop** at any time to cancel.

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

The banner shows **Download** and **Release page** (on iOS it shows only **Release page**, since the IPA has to be sideloaded manually). What **Download** does depends on how you installed the app:

| Installed from | **Download** action |
|---|---|
| AppImage | Downloads the new AppImage and replaces the running one in place. Restart the app to use the new version. |
| Linux / macOS archive (`.tar.gz`) | Same as AppImage - replaces the running binary in place. If the binary is not writable by your user (for example it lives in `/usr/local/bin`), the self-update fails with a permission error - use **Release page** to download the archive and replace the binary manually. |
| `.deb` | Saves the new `.deb` to your **Downloads** folder and shows the install command (`sudo apt install <path>`). |
| `.rpm` | Saves the new `.rpm` to **Downloads** and shows the install command (`sudo dnf install <path>` or `sudo zypper install <path>`). |
| Flatpak | Saves the new `.flatpak` bundle to **Downloads** and shows the install command (`flatpak install --user --reinstall <path>`). |
| macOS DMG | Saves the new `.dmg` to **Downloads**; open it and drag the app into **Applications**. |
| Windows MSIX | Saves the new `.msix` to **Downloads** and shows the `Add-AppxPackage` command. |
| Windows ZIP | Saves the new `.zip` to **Downloads**; extract it and replace the old `mtproxy-checker-gui.exe`. |
| Android APK | Opens the new APK URL in your browser - the browser downloads it and prompts you to install. |
| iOS/iPadOS IPA | No in-app download (unsigned IPAs must be sideloaded). The banner only shows **Release page**. |

Press **Release page** at any time to open the GitHub releases in your browser. Press **Later** to dismiss the banner.

The Homebrew cask is refreshed automatically by CI on every non-prerelease tag, so `brew upgrade --cask mtproxy-checker-gui` picks up the new version.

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
| Linux archive | `sudo rm /usr/local/bin/mtproxy-checker-gui` |
| macOS archive | `sudo rm /usr/local/bin/mtproxy-checker-gui` |
| Windows ZIP | delete `mtproxy-checker-gui.exe` |
| MSIX | `Get-AppxPackage *MtproxyCheckerGui* \| Remove-AppxPackage` |
| Android | long-press the app icon → Uninstall |
| iOS | long-press the app icon → Remove App |

---

## License

MIT