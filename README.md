# YAAP Radio plugins

The plugin hub: the list YAAP Radio shows in **Settings → Plugins → Plugin hub**, read from `index.json`. Each
plugin is its own program in its own GitHub repo; the station installs it from the repo's newest release.

<!-- plugins: made from index.json by tools/check -write -->
| Plugin | Kind | What | By |
|---|---|---|---|
| [yt-dlp](https://github.com/JMThomas00/yaap-ytdlp) | source | YouTube, YouTube Music, SoundCloud | JMThomas00 |
| [Spotify](https://github.com/JMThomas00/yaap-spotify) | player | Spotify | JMThomas00 |
<!-- /plugins -->

● in the app: from this list's own author. ◇: a community plugin (listed, not reviewed). Every plugin runs on
the station's computer as the person who installed it, so the app asks twice before installing a community one.

## Add your plugin
1. **Build it** with the plugin protocol: `PROTOCOL.md` and the `sdk` package in the YAAP Radio repo (Go plugins
   get all of it from the SDK). `yaap-ytdlp` is a full example, `release.sh` included.
2. **Release it** on GitHub, in a **public** repo with an open-source licence: a zip for `linux-amd64` and one for
   `linux-arm64`, named with both (`yaap-foo-0.1.0-linux-amd64.zip`), each holding `plugin.toml` and the program.
   GitHub's own SHA-256 digest is enough (or put a `<zip>.sha256` beside each). In `plugin.toml`, `id` is the one
   you list here, `version` is the release's tag (without the `v`), and `repo` is the repo you list here (updates
   come from it).
3. **List it**: a pull request adding one entry to `index.json`, at the end:

   ```json
   {
     "id": "foo",
     "name": "Foo",
     "repo": "you/yaap-foo",
     "kind": "source",
     "services": ["Foo Music"],
     "needs": ["ffmpeg"],
     "author": "Your Name",
     "license": "MIT",
     "homepage": "https://example.com/yaap-foo",
     "description": "One or two sentences for the hub: what it plays or does, and what it needs (an account…)."
   }
   ```

   `kind` is `source` (it hands the station audio: files or streams) or `player` (it plays on its own app or
   device, with the DJ between songs). `needs` (programs it runs) and `homepage` (else the repo's page) can be left
   out. Then run `go run ./tools/check -write` (it puts your plugin in the table above) and
   `go run ./tools/check -remote` (it reads your release the way the app will).

**What gets a plugin listed:** it does what its description says; it installs and starts from its release; it
asks before it touches anything outside its own folders, sends nothing anywhere the person didn't ask for, and its
source matches its release. **What doesn't:** anything that hides what it does, collects data on the quiet, or
gets around a service's paywall or DRM. A plugin that's listed and later breaks these comes off the list.

## The checks
Every pull request runs `tools/check` (`.github/workflows/check.yml`): the entries are complete and well formed,
ids and repos are unique, the table matches, and each plugin's newest release has its zips, checksums and a
`plugin.toml` that agrees with its entry.
