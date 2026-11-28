# Linn's media server

A minimal DLNA media server with a lightweight desktop interface for macOS, Windows, and Linux.

## Desktop application

```sh
go run .
```

Libraries added through the application window are saved in the user configuration directory. Closing the window hides the application in the system tray while the server continues running.

A normal launch opens the main window. Login autostart uses `--background` to stay in the system tray.

Fyne is pinned to 2.8.2, which checks for unavailable display modes when a monitor disconnects or macOS changes display state. The earlier 2.8.0 dependency could dereference a missing video mode and terminate the whole server.

## YouTube to DLNA

On macOS, click **Sign in to YouTube** in the server window. Sign in inside the main window’s embedded WebKit browser, then click **Connect YouTube**. Linn returns to the library and refreshes your lists. **Back to library** cancels sign-in and preserves your existing connection and library. The system WebKit engine stores its own session; no browser extension or additional browser installation is needed. Google may reject embedded sign-in; this path must be verified with your account.

On Windows and Linux, the sign-in button still opens the extension connection page. Load the included **Linn YouTube Connect** extension in a Chromium browser, sign in to YouTube, then use its **Connect YouTube** action on the connection tab.

The TV's YouTube folder contains Recommendations, Subscriptions, Watch later, Liked videos and Watch history. A connected account refreshes its lists at startup and every 5 minutes, including while the window is hidden; the button refreshes them immediately. The status shows the last successful refresh time. Failed refreshes are retried on the next interval, and overlapping refreshes are skipped. Each list currently contains up to 60 videos. Watch history reads the account's YouTube history in its returned order; playing a video through DLNA does not add it to YouTube history.

Browsing loads titles and thumbnails and prepares media addresses for the first three videos on the current page. Video is fetched only when the TV requests playback and is streamed as HEVC/AAC or H.264/AAC MPEG-TS through FFmpeg. No video file is saved. Thumbnails also pass through the Mac, so the TV only needs LAN access. The Mac must stay awake and retain access to YouTube (including its VPN, when needed).

Unprepared media addresses can take around 15 seconds to resolve. They are kept in memory for five minutes; page changes cancel unrelated preparation, and playback takes priority. HEAD probes do not start video retrieval. At most two streams run at once; closing a connection or stopping the server cancels its streaming processes. Seeking is not supported. Age-restricted, live and members-only playback has not been verified.

The main window has ordered codec and resolution pickers. Selecting an occupied priority swaps the two positions; changes are saved and apply to the next video. Defaults are HEVC → H.264 and 2160p (4K) → 1440p → 1080p → 720p → 480p. The first available resolution tier wins, without upscaling. Matching video codecs are copied; other sources use VideoToolbox on macOS and software encoding elsewhere. SDR is preferred. Public video extraction runs without account cookies first, with an authenticated retry when necessary. That retry includes Safari HLS formats alongside the default clients to avoid accepting a low-resolution fallback when higher quality is available. Personal lists still use the connected account. Application diagnostics record the selected video's ID, resolution and source codec.

The next codec is tried if the encoder fails before any media bytes are sent. Once streaming starts, changing codecs inside the response is unsafe. A TV reading bytes does not confirm successful decoding, so Linn does not record speculative device compatibility from HTTP traffic. If a TV rejects HEVC, move H.264 first. Playback must still be checked on each device; 4K encoding performance depends on the server hardware.

Experimental native DLNA search is implemented on the server; TV compatibility is not established. Linn announces `Search`, `dc:title`, `upnp:class`, and searchable containers; `and`/`or`, parentheses, class filters and pagination are supported. A title search from the server root or YouTube folder retrieves up to 30 public YouTube candidates per term (at most four terms), applies the DLNA filter, and returns playable video items. Root searches also include matching local media. Searches inside an existing feed only filter that feed. The first query may take 10–25 seconds; subsequent pages reuse a five-minute cache. At most eight query results remain in memory; video files are never written to disk. The bounded diagnostic log described below includes search parameters. Class-only searches enumerate the available catalogue without issuing an online text search.

Known limitation: search does not work on the tested LG webOS TV. During diagnosis it requested search capabilities and browsed the catalogue, but no `Search` command reached Linn. Server-side search and playback tests pass; this does not establish that the TV forwards text queries. This remains unresolved.

The main window shows the last DLNA search request's client IP, success count or error code. This confirms whether the TV actually sent a Search request. A television that only supports browsing cannot gain a search field through a server update; no folder keyboard or web search UI is added.

Install `yt-dlp`, `ffmpeg`, and Node.js 22 or newer. The app looks on `PATH`, in the `tools` directory beside its configuration file, and in `/opt/homebrew/bin` and `/usr/local/bin`. On macOS the app-specific directory is `~/Library/Application Support/FolderDLNA/tools`. Tools installed elsewhere can be linked into that directory. Update yt-dlp when YouTube changes its delivery format.

On macOS, the official unpacked `yt-dlp_macos.zip` distribution avoids extracting the standalone executable on every request. Keep the extracted directory together and link its `yt-dlp_macos` executable as `tools/yt-dlp`.

The app does not read other browsers’ databases or Keychain. On macOS it reads YouTube cookies from its own WebKit store only when you click **Connect YouTube**. Login pages run with normal WebKit security settings; top-level navigation is limited to HTTPS YouTube pages and Google account/consent pages. WebKit disk and memory caches are cleared when the embedded browser closes, while cookies and sign-in state persist. On other platforms, the extension sends YouTube cookies to a temporary loopback listener with a random one-use connection token. Sessions are stored in the app's private cache directory (mode 0600), used through temporary files for yt-dlp, and never written to logs. To reconnect or change accounts, use **Sign in to YouTube** again. Delete `~/Library/Caches/FolderDLNA/YouTube/.youtube-account.json` while the app is stopped to remove the exported connection. The macOS WebKit sign-in persists separately; sign out on YouTube in the embedded browser to remove that session. Login waits at most 10 minutes; each list request waits at most 45 seconds, and the UI supports cancellation and shows the current list. Lists become available as they finish. No direct OAuth integration is used: the public YouTube API does not provide the personal Home recommendations feed.

Optional integration tests (the account test uses the session already connected in Linn):

```sh
LINN_YOUTUBE_STREAM_TEST=1 go test -run TestYouTubeStreamingIntegration -v
LINN_YOUTUBE_4K_TEST=1 go test -run TestYouTube4KStreamingIntegration -v
LINN_YOUTUBE_SEARCH_TEST=1 LINN_YOUTUBE_ACCOUNT_TEST=1 go test -run TestYouTubeSearchIntegration -v
LINN_YOUTUBE_ACCOUNT_TEST=1 go test -run TestYouTubeAccountIntegration -v
```

## Headless mode

```sh
go run . -media "/path/to/videos" -name "My Videos"
```

## Local installation

On macOS, build, add `NSLocalNetworkUsageDescription`, sign with your Apple signing identity (so macOS preserves Local Network permission across rebuilds and restarts), and install to `~/Applications`:

```sh
./scripts/package-macos.sh --install
```

On other platforms:

```sh
go install fyne.io/tools/cmd/fyne@latest
fyne install
```

## Builds

For TV search troubleshooting, `FolderDLNA/dlna-requests.json` in the OS user cache directory keeps the latest 64 ContentDirectory events from the current server run. It records client addresses, Browse/Search parameters, HTTP status and timings. On macOS this is `~/Library/Caches/FolderDLNA/dlna-requests.json`. The private file is overwritten as new requests arrive; account credentials, video URLs and response bodies are excluded.

The same directory contains `application.log` with startup, normal exit and application errors, plus `crash.log` for unhandled Go panics and fatal runtime errors. Application logs rotate at 256 KiB with one previous file. The last nonempty crash report is preserved as `crash.log.previous` on restart. Files are private; native crashes and forced process termination still require macOS system diagnostics.

GitHub Actions runs the test suite and creates native packages for macOS, Windows, and Linux. Downloadable files are available in the artifacts of each `Build` workflow run.

File changes are applied after two identical background scans. The server then increments `SystemUpdateID`, sends `ContentDirectory` events, and repeats its SSDP `alive` announcement. `byebye` is reserved for shutdown, so refreshing a list does not disconnect the TV.

YouTube lists are cached as small metadata files and restored at startup. An empty recommendation response or an expired session does not erase the last successful lists. YouTube may rotate the browser session; if Linn asks you to reconnect, use **Sign in to YouTube** again. Only list metadata is cached, never video files.
