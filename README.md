<div align="center">

<img src="docs/images/icon.png" width="128" alt="Leonida Companion app icon">

# 🌴 Leonida Companion

### Every place. Every secret. One offline app.

**An unofficial GTA VI companion for Android & Windows** — 54 places, 51 secrets,
a 3,036-pin interactive map, all 61 cheat codes and a full 100% tracker.
No internet. No account. No permissions. Just you and Leonida.

[![Version](https://img.shields.io/badge/version-2.1-ff2e88?style=for-the-badge)](../../releases/latest)
[![Android](https://img.shields.io/badge/Android-APK-3ddc84?style=for-the-badge&logo=android&logoColor=white)](../../releases/latest)
[![Windows](https://img.shields.io/badge/Windows-.exe-0078d4?style=for-the-badge&logo=windows&logoColor=white)](../../releases/latest)
[![Offline](https://img.shields.io/badge/100%25-offline-7c3aed?style=for-the-badge)](../../releases/latest)

<img src="docs/images/hero.jpg" width="100%" alt="Neon beach boulevard at dusk — art deco hotels, palms and a classic car">

</div>

---

## ⬇️ Download

Grab the latest build from **[Releases](../../releases/latest)**:

| Platform | File | Size | Notes |
|---|---|---|---|
| 🤖 **Android** | `Leonida-Companion-v2.1.apk` | 2.6 MB | Android 8.0+ · zero permissions |
| 🪟 **Windows** | `Leonida-Companion-v2.1-Windows.exe` | 9.8 MB | Windows 10/11 64-bit · portable, no installer |
| 🍎 **iPhone / anywhere** | `leonida-companion.html` | 3.4 MB | The whole app in a single offline file |

> **Android:** download the APK, tap it, and allow “install unknown apps” for your
> browser when asked. You can turn that permission back off right after.
>
> **Windows:** just double-click the `.exe` — nothing to install. Because it isn't
> code-signed (this is a free fan project), SmartScreen may say “Windows protected
> your PC”: click **More info → Run anyway**. The full source is in this repo if
> you'd rather build it yourself.

---

## ✨ What's inside

- **📍 54 places** — the spots actually worth driving to, with how-to steps,
  rewards, stars, your own notes and a big satisfying tick when you've been.
- **👻 51 secrets** — the Skunk Ape, the UFO, the portal to 2002 Vice City,
  Arthur Morgan's hat and more. **Spoiler-safe mode** hides the details until
  you're ready.
- **🗺️ Interactive map with 3,036 pins across 48 layers** — secrets, landmarks,
  stunt jumps, flamingos, shops, safehouses, **501 random-event trigger spots**
  and more. Search any pin, filter by layer, mark things found, hide what's done.
- **🎮 All 61 cheat codes** — D-pad codes with unlock requirements and PS5/Xbox
  entry steps, tracking which ones you've unlocked.
- **💯 100% tracker** — completion counters, your own discoveries, and backup
  export/import so your progress survives a new phone.
- **🎲 Random hunt** — can't decide where to drive? Let the dice pick your next
  place or secret.
- **🌙 First Night in Leonida** — a ready-made 8-stop starter route in driving
  order, with the in-game clock conditions for each stop (the UFO only comes
  after 2 a.m.…) and little animator's notes on the performances you'll see.

<div align="center">
<img src="docs/images/screenshot-places.jpg" width="24%" alt="Places tab">
<img src="docs/images/screenshot-secrets.jpg" width="24%" alt="Secrets tab">
<img src="docs/images/screenshot-map.jpg" width="24%" alt="Interactive map">
<img src="docs/images/screenshot-cheats.jpg" width="24%" alt="Cheat codes">
<br>
<sub>Places · Secrets · Map · Cheats — the same app on phone and PC</sub>
<br><br>
<img src="docs/images/screenshot-desktop.jpg" width="90%" alt="Leonida Companion on Windows">
<br>
<sub>The Windows app — a real desktop window, still 100% offline</sub>
</div>

---

## 🔒 Private by design

- The Android APK declares **zero permissions** — it physically cannot use the
  internet, your location, or your files.
- The Windows `.exe` serves the app to its own window over `127.0.0.1` only.
  Nothing leaves your PC.
- Your ticks, stars and notes live **on your device**. No account, no cloud,
  no tracking, no ads.

<div align="center">
<img src="docs/images/map-preview.jpg" width="46%" alt="The Leonida map">
<img src="docs/images/keys.jpg" width="46%" alt="The Leonida Keys">
</div>

---

## 🛠️ Build it yourself

The whole companion is one self-contained file: [`app/leonida-companion.html`](app/leonida-companion.html).
Open it in any browser and it just works — that's also the iPhone version.

**Windows** (Go + WebView2, the runtime already on Windows 10/11):

```powershell
cd windows
copy ..\app\leonida-companion.html index.html
go run github.com/akavel/rsrc -manifest app.manifest -ico icon.ico -o rsrc_windows_amd64.syso -arch amd64
go build -trimpath -ldflags="-s -w -H windowsgui" -o Leonida-Companion.exe .
```

**Android**: the WebView wrapper source is in [`android/`](android/) — a single
`MainActivity`, no permissions in the manifest, with the same HTML file bundled
as its asset.

## ✅ Verify your download

SHA-256 of the v2.1 release files:

```
8ac1a5566db9fa6de139b7a7036577d8a3a0094a8c5b2d4ffa384707811c1ddf  Leonida-Companion-v2.1.apk
0341828535c00897ef335b8f6655cd7563e89dc91c0d7e3e66be1ac8ec1b5acc  Leonida-Companion-v2.1-Windows.exe
```

---

## 🙏 Credits

- Map pin data credited to **OpenLeonida**; random-event and easter-egg
  coordinates from the **GTA6Help / GTAVIMap** dataset (CC BY 4.0).
- Built by **Ali Deljouifar** ([@ALIDLPC](https://github.com/ALIDLPC)) —
  character animator, Leonida resident since 19 Nov 2026. 🌴

> **Disclaimer:** Leonida Companion is an unofficial, free fan project. It is not
> affiliated with, endorsed by, or connected to Rockstar Games or Take-Two
> Interactive. Grand Theft Auto and GTA VI are trademarks of Take-Two Interactive.
> All game content belongs to its respective owners.

<div align="center">
<img src="docs/images/swamp.jpg" width="100%" alt="The Leonida swamp at golden hour">
<br>
<sub>See you in Leonida. Drive safe — or don't. 🐊</sub>
</div>
