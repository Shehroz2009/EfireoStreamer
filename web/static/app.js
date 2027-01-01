(() => {
  "use strict";

  const $ = (id) => document.getElementById(id);

  const el = {
    layout: $("app-layout"),
    roleBadge: $("role-badge"),
    navRequestsLink: $("nav-requests-link"),
    navModeLink: $("nav-mode-link"),
    caBanner: $("ca-banner"),
    caBannerHint: $("ca-banner-hint"),
    btnTryHTTPS: $("btn-try-https"),
    btnDismissCA: $("btn-dismiss-ca"),
    viewerCount: $("viewer-count"),
    btnCopyLink: $("btn-copy-link"),
    shareModal: $("share-modal"),
    btnShareClose: $("btn-share-close"),
    shareQrImg: $("share-qr-img"),
    shareUrlInput: $("share-url-input"),
    btnShareCopy: $("btn-share-copy"),

    stage: $("stage"),
    video: $("video-player"),
    videoSubtitles: $("video-subtitles"),
    audio: $("audio-player"),
    audioStage: $("audio-stage"),
    visualizer: $("visualizer"),
    discMonogram: $("disc-monogram"),
    stageSubtitle: $("stage-subtitle"),

    livePill: $("live-pill"),
    livePillText: $("live-pill-text"),
    connectionPill: $("connection-pill"),
    joinOverlay: $("join-overlay"),
    btnJoinLive: $("btn-join-live"),
    pausedBanner: $("paused-banner"),

    btnLocalMute: $("btn-local-mute"),
    playerTransport: $("player-transport"),
    playerPrev: $("player-prev"),
    playerPlayPause: $("player-play-pause"),
    playerIconPlay: $("player-icon-play"),
    playerIconPause: $("player-icon-pause"),
    playerNext: $("player-next"),
    iconVolOn: $("icon-vol-on"),
    iconVolOff: $("icon-vol-off"),
    localVolume: $("local-volume"),
    btnStageMenu: $("btn-stage-menu"),
    stageMenu: $("stage-menu"),
    stageMenuQualityRow: $("stage-menu-quality-row"),
    btnWebRTC: $("btn-webrtc"),
    webrtcStateVal: $("webrtc-state-val"),
    btnPCMSync: $("btn-pcm-sync"),
    pcmSyncStateVal: $("pcm-sync-state-val"),
    btnSubtitles: $("btn-subtitles"),
    subtitlesStateVal: $("subtitles-state-val"),
    btnWakeLock: $("btn-wakelock"),
    wakeLockStateVal: $("wakelock-state-val"),
    localQuality: $("local-quality"),
    discCover: $("disc-cover"),
    eqCard: $("eq-card"),
    eqBands: $("eq-bands"),
    btnEqReset: $("btn-eq-reset"),
    syncStatusText: $("sync-status-text"),
    syncOffsetSlider: $("sync-offset-slider"),
    syncOffsetVal: $("sync-offset-val"),
    btnSyncOffsetReset: $("btn-sync-offset-reset"),
    requestsCard: $("requests-card"),
    requestsList: $("requests-list"),
    btnRequestsClear: $("btn-requests-clear"),
    timeDisplay: $("time-display"),
    btnResync: $("btn-resync"),
    resyncMenuVal: $("resync-menu-val"),
    btnTheater: $("btn-theater"),
    theaterStateVal: $("theater-state-val"),
    btnFullscreen: $("btn-fullscreen"),

    trackTitle: $("track-title"),
    trackArtist: $("track-artist"),
    trackKindTag: $("track-kind-tag"),
    serverQualityTag: $("server-quality-tag"),
    serverVolTag: $("server-vol-tag"),
    streamUptime: $("stream-uptime"),
    btnViewerName: $("btn-viewer-name"),
    viewerNameForm: $("viewer-name-form"),
    viewerNameInput: $("viewer-name-input"),
    btnViewerNameCancel: $("btn-viewer-name-cancel"),

    hostAuthCard: $("host-auth-card"),
    hostAuthForm: $("host-auth-form"),
    hostTokenInput: $("host-token-input"),
    hostAuthError: $("host-auth-error"),

    hostControls: $("host-controls"),
    hostAddCard: $("host-add-card"),
    addUrlForm: $("add-url-form"),
    addUrlInput: $("add-url-input"),
    btnAddUrlPlay: $("btn-add-url-play"),
    uploadRow: $("upload-row"),
    uploadFilesInput: $("upload-files-input"),
    btnUploadFiles: $("btn-upload-files"),
    addPathForm: $("add-path-form"),
    addPathInput: $("add-path-input"),
    btnOpenFS: $("btn-open-fs"),
    fsModal: $("fs-modal"),
    fsCurrentPath: $("fs-current-path"),
    btnFSUp: $("btn-fs-up"),
    btnFSRoots: $("btn-fs-roots"),
    btnFSClose: $("btn-fs-close"),
    fsShortcuts: $("fs-shortcuts"),
    fsList: $("fs-list"),
    btnFSPickDir: $("btn-fs-pick-dir"),
    btnFSAddSelected: $("btn-fs-add-selected"),
    hostControlsHint: $("host-controls-hint"),
    hostToolbar: $("host-toolbar"),
    qualitySelect: $("quality-select"),
    rateSelect: $("rate-select"),
    scrubRow: $("scrub-row"),
    hostSeek: $("host-seek"),
    scrubCurrent: $("scrub-current"),
    scrubTotal: $("scrub-total"),
    ctrlServerMute: $("ctrl-server-mute"),
    srvIconVolOn: $("srv-icon-vol-on"),
    srvIconVolOff: $("srv-icon-vol-off"),
    hostVolume: $("host-volume"),
    hostVolumeVal: $("host-volume-val"),

    hostViewersCard: $("host-viewers-card"),
    btnRevokeAll: $("btn-revoke-all"),
    toggleTokenless: $("toggle-tokenless"),
    viewersList: $("viewers-list"),

    ctrlShuffle: $("ctrl-shuffle"),
    ctrlRepeat: $("ctrl-repeat"),
    ctrlRepeatLabel: $("ctrl-repeat-label"),
    ctrlPrev: $("ctrl-prev"),
    ctrlBack30: $("ctrl-back-30"),
    ctrlBack10: $("ctrl-back-10"),
    ctrlPlayPause: $("ctrl-play-pause"),
    ctrlIconPlay: $("ctrl-icon-play"),
    ctrlIconPause: $("ctrl-icon-pause"),
    ctrlFwd10: $("ctrl-fwd-10"),
    ctrlFwd30: $("ctrl-fwd-30"),
    ctrlNext: $("ctrl-next"),
    ctrlRestart: $("ctrl-restart"),

    queueHeading: $("queue-heading"),
    queueSummary: $("queue-summary"),
    queueBadges: $("queue-badges"),
    btnExportPlaylist: $("btn-export-playlist"),
    queueSearchWrap: $("queue-search-wrap"),
    queueSearch: $("queue-search"),
    mediaHlsBar: $("media-hls-bar"),
    queueList: $("queue-list"),
    sysaudioInfo: $("sysaudio-info"),
    sysDeviceName: $("sys-device-name"),
    sysStreamKey: $("sys-stream-key"),
    sysStreamCode: $("sys-stream-code"),
    sysHlsRow: $("sys-hls-row"),
    brandLink: document.querySelector(".brand"),

    toast: $("live-status"),
  };

  const isControlRoute = window.location.pathname.startsWith("/control");
  const urlParams = new URLSearchParams(window.location.search);
  const queryToken = urlParams.get("token") || "";
  const isExplicitViewMode = urlParams.get("view") === "1";

  function readCookie(name) {
    const parts = (document.cookie || "").split(";");
    for (const part of parts) {
      const [k, ...rest] = part.trim().split("=");
      if (k === name) return decodeURIComponent(rest.join("="));
    }
    return "";
  }

  function writeClientIDCookie(id) {
    try {
      document.cookie = `efireostreamer_client_id=${encodeURIComponent(id)}; Path=/; Max-Age=2592000; SameSite=Lax`;
    } catch (_e) {}
  }

  function getOrCreateClientId() {
    const key = "efireostreamer_client_id";
    let id = "";
    try {
      const existing = localStorage.getItem(key);
      if (existing && existing.length >= 8) id = existing;
    } catch (_e) {}
    if (!id) {
      const fromCookie = readCookie(key);
      if (fromCookie && fromCookie.length >= 8) id = fromCookie;
    }
    if (!id) {
      const bytes = new Uint8Array(12);
      if (window.crypto && window.crypto.getRandomValues) {
        window.crypto.getRandomValues(bytes);
      } else {
        for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
      }
      id = Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
    }
    try { localStorage.setItem(key, id); } catch (_e) {}
    writeClientIDCookie(id);
    return id;
  }

  function loadViewerName() {
    try { return (localStorage.getItem("efireostreamer_viewer_name") || "").trim(); } catch (_e) { return ""; }
  }

  function loadLocalQuality() {
    try { return localStorage.getItem("efireostreamer_local_quality") || "auto"; } catch (_e) { return "auto"; }
  }

  function loadSyncOffsetMs() {
    try {
      const v = Number(localStorage.getItem("efireostreamer_sync_offset_ms") || "0");
      if (!Number.isFinite(v)) return 0;
      return Math.max(-500, Math.min(500, Math.round(v)));
    } catch (_e) {
      return 0;
    }
  }

  function saveSyncOffsetMs(ms) {
    try { localStorage.setItem("efireostreamer_sync_offset_ms", String(ms)); } catch (_e) {}
  }

  const QUALITY_RANK = { original: 4, "720p": 3, "480p": 2, "360p": 1, audio: 0 };

  const clientId = getOrCreateClientId();
  let viewerName = loadViewerName();
  let manualQuality = loadLocalQuality();
  let localSyncOffsetMs = loadSyncOffsetMs();
  let autoCapQuality = "original";
  let speedTestStarted = false;
  let myVotes = {};
  let isHost = false;
  let canControl = false;
  let tokenlessGranted = false;
  let wasUnlockedOnControl = false;
  let permissionsInitialized = false;
  let activeEventSource = null;
  let activeWS = null;
  let wsConnected = false;
  let viewersCache = [];
  let hasFFmpeg = false;
  let webrtcEnabled = false;
  let useWebRTC = false;
  let rtcPC = null;
  let rtcStream = null;
  try {
    useWebRTC = localStorage.getItem("efireostreamer_webrtc") === "1";
  } catch (_e) {}
  let wantWakeLock = false;
  let wakeLockSentinel = null;
  let wantSubtitles = true;
  let subtitleTrackID = null;
  let subtitleAvailable = false;
  let wantPCMSync = true;
  let pcmWS = null;
  let pcmGainNode = null;
  let pcmActive = false;
  let pcmSampleRate = 48000;
  let pcmChannels = 2;
  let pcmNextPlayTime = 0;
  let pcmSources = [];
  try {
    wantWakeLock = localStorage.getItem("efireostreamer_wakelock") === "1";
    const subPref = localStorage.getItem("efireostreamer_subtitles");
    if (subPref === "0") wantSubtitles = false;
    const pcmPref = localStorage.getItem("efireostreamer_pcm_sync");
    if (pcmPref === "0") wantPCMSync = false;
  } catch (_e) {}
  let mediaHlsEnabled = false;
  let httpPort = 0;
  let httpLanUrls = [];
  let httpsPort = 0;
  let caAvailable = false;
  let lanUrls = [];
  let state = null;
  let lastStateVersion = 0;
  let lastServerSignalMs = 0;
  let lastEndFetchMs = 0;
  let lastMediaLoadMs = 0;
  let activeLoadToken = 0;
  let serverOffsetMs = 0;
  let clockSynced = false;
  let clockAnchorPerfMs = 0;
  let clockAnchorServerMs = 0;
  let clockSamples = [];
  let lastClockRttMs = 0;
  let lastHardSeekMs = 0;
  let lastSyncErrMs = 0;
  let currentTrackID = null;
  let currentMode = null;
  let currentQuality = "original";
  let userUnlocked = false;
  let isScrubbing = false;
  let isDraggingHostVolume = false;
  let hostVolThrottleTimer = null;
  let queueFilter = "";
  let toastTimer = null;
  let mediaSessionBoundKey = "";

  function canOpenControlStudio() {
    return isHost || (canControl && tokenlessGranted);
  }

  function hasActiveControls() {
    return isControlRoute ? canOpenControlStudio() : (!isHost && canControl);
  }

  function maybeAutoRedirectToControl() {
    if (!isControlRoute && !isExplicitViewMode && canOpenControlStudio()) {
      window.location.replace("/control");
      return true;
    }
    return false;
  }

  function maybeRedirectOutOfControl() {
    if (isControlRoute && !isHost && wasUnlockedOnControl && !(canControl && tokenlessGranted)) {
      const msg = !canControl
        ? "Хост отозвал доступ к управлению"
        : "Хост включил требование токена для /control";
      try { sessionStorage.setItem("efireostreamer_notice", msg); } catch (_e) {}
      window.location.replace("/");
      return true;
    }
    return false;
  }

  function setMediaAction(action, handler) {
    if (!("mediaSession" in navigator)) return;
    try {
      navigator.mediaSession.setActionHandler(action, handler);
    } catch (_e) {}
  }

  function bindMediaSessionHandlers() {
    if (!("mediaSession" in navigator)) return;
    const controls = hasActiveControls();
    const isSys = Boolean(state && state.mode === "system-audio");
    const key = `${controls ? 1 : 0}:${isSys ? 1 : 0}`;
    if (mediaSessionBoundKey === key) return;
    mediaSessionBoundKey = key;

    if (controls) {
      setMediaAction("play", () => {
        userUnlocked = true;
        el.joinOverlay.hidden = true;
        sendControl("play");
      });
      setMediaAction("pause", () => {
        sendControl("pause");
      });
      setMediaAction("previoustrack", isSys ? null : () => sendControl("prev"));
      setMediaAction("nexttrack", isSys ? null : () => sendControl("next"));
      setMediaAction("seekbackward", isSys ? null : (details) => {
        const offset = (details && details.seekOffset) ? details.seekOffset : 10;
        sendControl("seek_by", { delta: -offset });
      });
      setMediaAction("seekforward", isSys ? null : (details) => {
        const offset = (details && details.seekOffset) ? details.seekOffset : 10;
        sendControl("seek_by", { delta: offset });
      });
      setMediaAction("seekto", isSys ? null : (details) => {
        if (details && typeof details.seekTime === "number") {
          sendControl("seek", { position: details.seekTime });
        }
      });
    } else {
      setMediaAction("play", () => {
        userUnlocked = true;
        el.joinOverlay.hidden = true;
        tryPlay(activeMediaEl());
      });
      setMediaAction("pause", () => {
        activeMediaEl().pause();
      });
      setMediaAction("previoustrack", null);
      setMediaAction("nexttrack", null);
      setMediaAction("seekbackward", null);
      setMediaAction("seekforward", null);
      setMediaAction("seekto", null);
    }
  }

  function updateMediaSessionMetadata() {
    if (!("mediaSession" in navigator) || !state) return;
    try {
      const isSys = state.mode === "system-audio";
      const track = state.currentTrack;
      const title = isSys
        ? (state.streamTitle || "Системный звук")
        : (track ? track.title : "EfireoStreamer");
      const artist = isSys
        ? (state.systemAudioDevice || "Прямой эфир")
        : (track ? ([track.artist, track.album].filter(Boolean).join(" • ") || `Трек ${state.cursor + 1} из ${(state.queue || []).length}`) : "Прямой эфир");
      if (typeof MediaMetadata !== "undefined") {
        navigator.mediaSession.metadata = new MediaMetadata({
          title,
          artist,
          album: "EfireoStreamer",
        });
      }
      navigator.mediaSession.playbackState = state.playing ? "playing" : "paused";
    } catch (_e) {}
    updateMediaSessionPosition();
  }

  function updateMediaSessionPosition() {
    if (!("mediaSession" in navigator) || typeof navigator.mediaSession.setPositionState !== "function" || !state) return;
    if (state.mode !== "media" || !state.currentTrack) return;
    const active = activeMediaEl();
    const dur = state.currentTrack.duration > 0
      ? state.currentTrack.duration
      : (Number.isFinite(active.duration) && active.duration > 0 ? active.duration : 0);
    if (dur <= 0) return;
    try {
      const pos = Math.min(dur, Math.max(0, expectedPosition()));
      navigator.mediaSession.setPositionState({
        duration: dur,
        playbackRate: state.rate || 1,
        position: pos,
      });
    } catch (_e) {}
  }

  // Audio visualizer state
  let audioCtx = null;
  let analyser = null;
  let analyserData = null;
  let wiredMediaElements = new WeakSet();
  let visPhase = 0;

  // Локальный эквалайзер этого устройства (Web Audio; ничего устанавливать не нужно).
  const EQ_BANDS = [
    { key: "60", freq: 60, type: "lowshelf", label: "60 Гц" },
    { key: "230", freq: 230, type: "peaking", label: "230 Гц" },
    { key: "900", freq: 900, type: "peaking", label: "900 Гц" },
    { key: "3500", freq: 3500, type: "peaking", label: "3.5 кГц" },
    { key: "10000", freq: 10000, type: "highshelf", label: "10 кГц" },
  ];
  let eqNodes = [];
  let eqGains = loadEqGains();

  function loadEqGains() {
    try {
      const raw = JSON.parse(localStorage.getItem("efireostreamer_eq") || "{}");
      const out = {};
      for (const band of EQ_BANDS) {
        const v = Number(raw && raw[band.key]);
        out[band.key] = Number.isFinite(v) ? Math.max(-12, Math.min(12, v)) : 0;
      }
      return out;
    } catch (_e) {
      const out = {};
      for (const band of EQ_BANDS) out[band.key] = 0;
      return out;
    }
  }

  function saveEqGains() {
    try { localStorage.setItem("efireostreamer_eq", JSON.stringify(eqGains)); } catch (_e) {}
  }

  function ensureEqChain() {
    if (!audioCtx || eqNodes.length) return;
    let prev = null;
    eqNodes = EQ_BANDS.map((band) => {
      const f = audioCtx.createBiquadFilter();
      f.type = band.type;
      f.frequency.value = band.freq;
      if (band.type === "peaking") f.Q.value = 0.9;
      f.gain.value = eqGains[band.key] || 0;
      if (prev) prev.connect(f);
      prev = f;
      return f;
    });
  }

  function applyEqGains() {
    if (!audioCtx) return;
    ensureEqChain();
    eqNodes.forEach((f, i) => {
      const band = EQ_BANDS[i];
      const g = eqGains[band.key] || 0;
      try {
        f.gain.setTargetAtTime(g, audioCtx.currentTime, 0.02);
      } catch (_e) {
        f.gain.value = g;
      }
    });
  }

  function buildEqUI() {
    if (!el.eqBands) return;
    el.eqBands.innerHTML = "";
    EQ_BANDS.forEach((band) => {
      const row = document.createElement("div");
      row.className = "eq-band";

      const label = document.createElement("span");
      label.className = "eq-band-label";
      label.textContent = band.label;

      const input = document.createElement("input");
      input.type = "range";
      input.min = "-12";
      input.max = "12";
      input.step = "0.5";
      input.value = String(eqGains[band.key] || 0);
      input.className = "range-slider eq-band-slider";
      input.setAttribute("aria-label", `Эквалайзер ${band.label}`);
      syncSliderCSS(input);

      const val = document.createElement("span");
      val.className = "eq-band-val tabular";
      const render = () => {
        const g = Number(input.value);
        val.textContent = `${g > 0 ? "+" : ""}${g.toFixed(1)} dB`;
        syncSliderCSS(input);
      };
      render();

      input.addEventListener("input", () => {
        eqGains[band.key] = Number(input.value);
        saveEqGains();
        applyEqGains();
        render();
      });

      row.append(label, input, val);
      el.eqBands.append(row);
    });
  }

  function syncSliderCSS(slider) {
    slider.style.setProperty("--attr-min", slider.min || "0");
    slider.style.setProperty("--attr-max", slider.max || "100");
    slider.style.setProperty("--control-value", slider.value);
  }

  function showToast(msg) {
    el.toast.textContent = msg;
    el.toast.classList.add("visible");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.toast.classList.remove("visible"), 2600);
  }

  function formatTime(sec) {
    if (!Number.isFinite(sec) || sec < 0) sec = 0;
    const total = Math.floor(sec);
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    const mm = String(m).padStart(2, "0");
    const ss = String(s).padStart(2, "0");
    return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
  }

  // Локальное качество с приоритетами:
  // 1. Если пользователь вручную выбрал пресет (не "auto") — используется он (сервер его не перебивает).
  // 2. В режиме "auto" берётся минимум между серверным качеством и лимитом авто-теста скорости:
  //    если авто-тест выставил ниже — остаётся ниже; если выше — действует смена качества на сервере.
  function effectiveQuality() {
    if (!hasFFmpeg) return "original";
    if (manualQuality && manualQuality !== "auto") {
      return manualQuality;
    }
    const srvQ = (state && state.quality) ? state.quality : "original";
    const srvRank = Object.prototype.hasOwnProperty.call(QUALITY_RANK, srvQ) ? QUALITY_RANK[srvQ] : 4;
    const capRank = Object.prototype.hasOwnProperty.call(QUALITY_RANK, autoCapQuality) ? QUALITY_RANK[autoCapQuality] : 4;
    return capRank < srvRank ? autoCapQuality : srvQ;
  }

  function updateAutoQualityLabel() {
    if (!el.localQuality || !el.localQuality.options.length) return;
    const autoOpt = el.localQuality.options[0];
    if (!autoOpt || autoOpt.value !== "auto") return;
    const capLabels = { original: "Ориг", "720p": "720p", "480p": "480p", "360p": "360p", audio: "Звук" };
    if (autoCapQuality !== "original") {
      autoOpt.textContent = `Авто (${capLabels[autoCapQuality] || autoCapQuality})`;
    } else {
      autoOpt.textContent = "Авто";
    }
  }

  async function runSpeedAutoTest() {
    if (speedTestStarted || !hasFFmpeg || !state || state.mode !== "media") return;
    speedTestStarted = true;
    const testBytes = 524288;
    const t0 = (window.performance && typeof performance.now === "function") ? performance.now() : Date.now();
    try {
      const res = await fetch(`/api/speedtest?bytes=${testBytes}&t=${Date.now()}`, { cache: "no-store" });
      if (!res.ok) return;
      const buf = await res.arrayBuffer();
      const t1 = (window.performance && typeof performance.now === "function") ? performance.now() : Date.now();
      const dtSec = Math.max(0.005, (t1 - t0) / 1000);
      const mbps = (buf.byteLength * 8) / (dtSec * 1e6);

      let nextCap = "original";
      if (mbps >= 8) nextCap = "original";
      else if (mbps >= 3.5) nextCap = "720p";
      else if (mbps >= 1.8) nextCap = "480p";
      else if (mbps >= 0.9) nextCap = "360p";
      else nextCap = "audio";

      const prevEff = effectiveQuality();
      autoCapQuality = nextCap;
      updateAutoQualityLabel();
      const nextEff = effectiveQuality();
      if (prevEff !== nextEff) {
        renderUI();
        syncMediaPlayback(true);
        showToast(`Авто-тест скорости (${mbps.toFixed(1)} Мбит/с): качество ${nextEff}`);
      }
    } catch (_e) {}
  }

  function activeMediaEl() {
    if (state && state.mode === "media" && state.currentTrack && state.currentTrack.kind === "video" && effectiveQuality() !== "audio") {
      return el.video;
    }
    return el.audio;
  }

  function nowServerMs() {
    if (clockSynced && window.performance && typeof performance.now === "function") {
      return clockAnchorServerMs + (performance.now() - clockAnchorPerfMs);
    }
    return Date.now() + serverOffsetMs;
  }

  async function sampleServerClockOnce() {
    if (!window.performance || typeof performance.now !== "function") return false;
    try {
      const t0 = performance.now();
      const res = await fetch(`/api/time?t=${Date.now()}`, { cache: "no-store" });
      if (!res.ok) return false;
      const data = await res.json();
      const t3 = performance.now();
      if (!data || typeof data.serverTimeMs !== "number" || !Number.isFinite(data.serverTimeMs)) {
        return false;
      }
      const rtt = Math.max(0, t3 - t0);
      const serverAtT3 = data.serverTimeMs + rtt / 2;
      const offset = serverAtT3 - t3;
      clockSamples.push({ rtt, offset, t3, serverAtT3 });
      if (clockSamples.length > 12) {
        clockSamples.shift();
      }
      let best = clockSamples[0];
      for (let i = 1; i < clockSamples.length; i++) {
        if (clockSamples[i].rtt < best.rtt) {
          best = clockSamples[i];
        }
      }
      clockAnchorPerfMs = best.t3;
      clockAnchorServerMs = best.serverAtT3;
      serverOffsetMs = Math.round(best.serverAtT3 - Date.now());
      lastClockRttMs = best.rtt;
      clockSynced = true;
      updateSyncReadout();
      return true;
    } catch (_e) {
      return false;
    }
  }

  async function syncServerClock(count = 5) {
    for (let i = 0; i < count; i++) {
      await sampleServerClockOnce();
      if (i + 1 < count) {
        await new Promise((resolve) => setTimeout(resolve, 100));
      }
    }
  }

  function isTimeBuffered(mediaEl, sec) {
    if (!mediaEl || !mediaEl.buffered || sec < 0) return false;
    for (let i = 0; i < mediaEl.buffered.length; i++) {
      if (sec >= mediaEl.buffered.start(i) && sec <= mediaEl.buffered.end(i) - 0.15) {
        return true;
      }
    }
    return false;
  }

  function updateSyncReadout() {
    const sign = lastSyncErrMs > 0 ? "+" : "";
    const rttText = clockSynced ? `RTT ${Math.round(lastClockRttMs)} мс` : "нет NTP";
    const text = `${sign}${lastSyncErrMs} мс • ${rttText}`;
    if (el.syncStatusText) {
      el.syncStatusText.textContent = text;
    }
    if (el.btnResync) {
      el.btnResync.title = `Синхронизация: ${text}`;
    }
    if (el.resyncMenuVal) {
      el.resyncMenuVal.textContent = `${sign}${lastSyncErrMs} мс`;
    }
  }

  function initSyncOffsetUI() {
    if (!el.syncOffsetSlider) return;
    const renderVal = () => {
      const v = localSyncOffsetMs;
      el.syncOffsetSlider.value = String(v);
      syncSliderCSS(el.syncOffsetSlider);
      if (el.syncOffsetVal) {
        el.syncOffsetVal.textContent = `${v > 0 ? "+" : ""}${v} мс`;
      }
    };
    renderVal();
    el.syncOffsetSlider.addEventListener("input", () => {
      localSyncOffsetMs = Math.max(-500, Math.min(500, Math.round(Number(el.syncOffsetSlider.value) || 0)));
      saveSyncOffsetMs(localSyncOffsetMs);
      renderVal();
    });
    if (el.btnSyncOffsetReset) {
      el.btnSyncOffsetReset.addEventListener("click", () => {
        localSyncOffsetMs = 0;
        saveSyncOffsetMs(0);
        renderVal();
      });
    }
    updateSyncReadout();
  }

  function expectedPosition() {
    if (!state) return 0;
    if (state.mode !== "media") return 0;
    if (state.currentTrack && state.currentTrack.isLive) return 0;
    let pos = state.position || 0;
    if (state.playing) {
      const elapsedSec = Math.max(0, (nowServerMs() - state.serverTimeMs) / 1000);
      pos += elapsedSec * (state.rate || 1);
      if (audioCtx && typeof audioCtx.outputLatency === "number" && audioCtx.outputLatency > 0 && audioCtx.outputLatency < 0.5) {
        pos += audioCtx.outputLatency;
      }
      if (localSyncOffsetMs !== 0) {
        pos += localSyncOffsetMs / 1000;
      }
    }
    if (state.currentTrack && state.currentTrack.duration > 0) {
      pos = Math.min(pos, state.currentTrack.duration);
    }
    return Math.max(0, pos);
  }

  function runSyncPLL() {
    if (!state || state.mode !== "media" || !state.playing || useWebRTC) return;
    const track = state.currentTrack;
    if (!track || track.isLive) return;
    const active = activeMediaEl();
    if (!active || active.paused || active.readyState < 2 || active.seeking || active.ended) return;

    active.preservesPitch = true;
    active.mozPreservesPitch = true;
    active.webkitPreservesPitch = true;

    const baseRate = state.rate || 1;
    const targetPos = expectedPosition();
    const isTranscoded = active.dataset.transcoded === "1";
    const offset = isTranscoded ? Number(active.dataset.transcodeOffset || "0") : 0;
    const actualPos = offset + (active.currentTime || 0);
    const err = actualPos - targetPos;
    lastSyncErrMs = Math.round(err * 1000);
    updateSyncReadout();

    const absErr = Math.abs(err);
    if (absErr <= 0.025) {
      if (Math.abs(active.playbackRate - baseRate) > 0.001) {
        active.playbackRate = baseRate;
      }
      return;
    }

    if (absErr <= 0.45) {
      const delta = Math.max(-0.08, Math.min(0.08, -err * 0.35));
      active.playbackRate = baseRate * (1 + delta);
      return;
    }

    if (Date.now() - lastHardSeekMs <= 1500) return;

    if (!isTranscoded) {
      const dur = track.duration > 0
        ? track.duration
        : (Number.isFinite(active.duration) && active.duration > 0 ? active.duration : 0);
      const seekTo = Math.max(0, dur > 1 ? Math.min(targetPos + 0.04, dur - 0.5) : targetPos + 0.04);
      try {
        active.currentTime = seekTo;
        active.playbackRate = baseRate;
        lastHardSeekMs = Date.now();
      } catch (_e) {}
      return;
    }

    const targetLocal = targetPos - offset;
    if (targetLocal >= 0 && isTimeBuffered(active, targetLocal)) {
      try {
        active.currentTime = targetLocal;
        active.playbackRate = baseRate;
        lastHardSeekMs = Date.now();
      } catch (_e) {}
      return;
    }

    if (absErr <= 2.5) {
      const delta = Math.max(-0.10, Math.min(0.10, -err * 0.4));
      active.playbackRate = baseRate * (1 + delta);
      return;
    }

    if (Date.now() - lastMediaLoadMs > 6000) {
      lastHardSeekMs = Date.now();
      syncMediaPlayback(true);
    }
  }

  function setIconHidden(node, hide) {
    if (!node) return;
    if (hide) {
      node.setAttribute("hidden", "");
      node.style.display = "none";
    } else {
      node.removeAttribute("hidden");
      node.style.display = "";
    }
  }

  function applyLocalVolume() {
    const localVol = Number(el.localVolume.value) / 100;
    const localMuted = el.btnLocalMute.getAttribute("aria-pressed") === "true";
    const serverVol = (state && typeof state.volume === "number") ? (state.volume / 100) : 1;
    const serverMuted = Boolean(state && state.muted);
    const effectiveMuted = localMuted || serverMuted || localVol === 0 || serverVol === 0;
    const effectiveVol = effectiveMuted ? 0 : Math.max(0, Math.min(1, localVol * serverVol));

    el.audio.volume = effectiveVol;
    el.video.volume = effectiveVol;
    el.audio.muted = effectiveMuted;
    el.video.muted = effectiveMuted;
    if (pcmGainNode && audioCtx) {
      try {
        pcmGainNode.gain.setTargetAtTime(effectiveMuted ? 0 : effectiveVol, audioCtx.currentTime, 0.015);
      } catch (_e) {
        pcmGainNode.gain.value = effectiveMuted ? 0 : effectiveVol;
      }
    }
    setIconHidden(el.iconVolOn, localMuted || localVol === 0);
    setIconHidden(el.iconVolOff, !(localMuted || localVol === 0));
    el.localVolume.setAttribute("aria-valuetext", localMuted ? "Без звука" : `${el.localVolume.value}%`);
    syncSliderCSS(el.localVolume);
  }

  function ensureAudioContext(mediaEl) {
    try {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (!AC) return;
      if (!audioCtx) {
        audioCtx = new AC();
        analyser = audioCtx.createAnalyser();
        analyser.fftSize = 128;
        analyser.smoothingTimeConstant = 0.82;
        analyserData = new Uint8Array(analyser.frequencyBinCount);
      }
      if (audioCtx.state === "suspended") {
        audioCtx.resume().catch(() => {});
      }
      if (!wiredMediaElements.has(mediaEl)) {
        const src = audioCtx.createMediaElementSource(mediaEl);
        ensureEqChain();
        // Цепочка: source → эквалайзер → анализатор → выход
        if (eqNodes.length) {
          src.connect(eqNodes[0]);
          eqNodes[eqNodes.length - 1].connect(analyser);
        } else {
          src.connect(analyser);
        }
        analyser.connect(audioCtx.destination);
        wiredMediaElements.add(mediaEl);
      }
    } catch (_e) {
      // Fallback visualizer runs cleanly if Web Audio is restricted (e.g. HLS on iOS Safari)
    }
  }

  async function tryPlay(mediaEl) {
    try {
      await mediaEl.play();
      userUnlocked = true;
      el.joinOverlay.hidden = true;
    } catch (err) {
      const errName = (err && err.name) ? String(err.name) : "";
      if (errName === "AbortError") {
        return;
      }
      if (errName === "NotAllowedError" || !userUnlocked) {
        el.joinOverlay.hidden = false;
      }
    }
  }

  // Обложка текущего трека: грузим /api/cover/<id>; при 404 скрываем и показываем монограмму.
  let coverTrackID = null;
  let coverObjectURL = "";

  function updateDiscCover(track) {
    if (!el.discCover) return;
    const nextID = track ? track.id : null;
    if (nextID === coverTrackID) return;
    coverTrackID = nextID;

    if (coverObjectURL) {
      try { URL.revokeObjectURL(coverObjectURL); } catch (_e) {}
      coverObjectURL = "";
    }
    el.discCover.hidden = true;
    el.discCover.removeAttribute("src");
    if (nextID === null) return;

    fetch(`/api/cover/${nextID}`, { cache: "force-cache" })
      .then((res) => {
        if (!res.ok) throw new Error("no cover");
        return res.blob();
      })
      .then((blob) => {
        if (coverTrackID !== nextID) return; // трек уже сменился
        if (coverObjectURL) {
          try { URL.revokeObjectURL(coverObjectURL); } catch (_e) {}
        }
        coverObjectURL = URL.createObjectURL(blob);
        el.discCover.src = coverObjectURL;
        el.discCover.hidden = false;
      })
      .catch(() => {
        // Нет обложки — остаётся монограмма
      });
  }

  function makeMonogram(title) {
    const words = (title || "LS").replace(/[^a-zA-Z0-9\u0400-\u04FF\s]/g, "").trim().split(/\s+/).filter(Boolean);
    if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
    return (words[0] || "LS").slice(0, 2).toUpperCase();
  }

  function setupSystemAudioStream() {
    el.video.pause();
    el.video.removeAttribute("src");
    el.video.hidden = true;
    el.audioStage.hidden = false;
    el.stage.dataset.kind = "audio";

    // iOS Safari natively prefers HLS for live audio streams when available
    const isIOS = /iPad|iPhone|iPod/.test(navigator.userAgent) ||
      (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
    const canNativeHLS = el.audio.canPlayType("application/vnd.apple.mpegurl") !== "";
    const fallbackURL = state.systemAudioUrl || (state.systemAudioFormat === "wav" ? "/stream/live.wav" : "/stream/live.mp3");
    const targetURL = (isIOS && canNativeHLS && state.hlsReady)
      ? "/stream/hls/live.m3u8"
      : fallbackURL;

    if (!el.audio.dataset.streamUrl || el.audio.dataset.streamUrl !== targetURL) {
      el.audio.dataset.streamUrl = targetURL;
      el.audio.src = targetURL + "?t=" + Date.now();
      el.audio.load();
    }

    if (state.playing) {
      tryPlay(el.audio);
    } else {
      el.audio.pause();
    }
  }

  function resetMediaElement(m) {
    m.pause();
    if (m.getAttribute("src")) {
      m.removeAttribute("src");
      m.load(); // Immediately aborts in-flight download and drops buffered chunks
    }
  }

  function setStageMenuOpen(open) {
    if (!el.stageMenu || !el.btnStageMenu) return;
    el.stageMenu.hidden = !open;
    el.btnStageMenu.setAttribute("aria-expanded", open ? "true" : "false");
  }

  function updateWebRTCButton() {
    if (!el.btnWebRTC) return;
    const supported = typeof RTCPeerConnection !== "undefined";
    el.btnWebRTC.hidden = !(webrtcEnabled && supported);
    el.btnWebRTC.setAttribute("aria-pressed", useWebRTC ? "true" : "false");
    el.btnWebRTC.setAttribute("aria-checked", useWebRTC ? "true" : "false");
    if (el.webrtcStateVal) {
      el.webrtcStateVal.textContent = useWebRTC ? "Вкл" : "Выкл";
    }
    el.btnWebRTC.title = useWebRTC
      ? "WebRTC активен (задержка <1с) — нажмите для возврата на HTTP"
      : "Включить WebRTC (задержка <1с)";
  }

  function stopWebRTC(fallbackToHTTP) {
    if (rtcPC) {
      try { rtcPC.onconnectionstatechange = null; } catch (_e) {}
      try { rtcPC.ontrack = null; } catch (_e) {}
      try { rtcPC.close(); } catch (_e) {}
      rtcPC = null;
    }
    rtcStream = null;
    if (el.video.srcObject) el.video.srcObject = null;
    if (el.audio.srcObject) el.audio.srcObject = null;
    if (fallbackToHTTP) {
      useWebRTC = false;
      try { localStorage.setItem("efireostreamer_webrtc", "0"); } catch (_e) {}
      updateWebRTCButton();
      currentTrackID = null;
      syncMediaPlayback(true);
    }
  }

  async function startWebRTC() {
    if (!webrtcEnabled || typeof RTCPeerConnection === "undefined") {
      stopWebRTC(true);
      return;
    }
    stopWebRTC(false);
    resetMediaElement(el.audio);
    resetMediaElement(el.video);

    let pc;
    try {
      pc = new RTCPeerConnection({ iceServers: [] });
    } catch (_e) {
      showToast("WebRTC недоступен — используется HTTP");
      stopWebRTC(true);
      return;
    }
    rtcPC = pc;
    rtcStream = new MediaStream();

    pc.addTransceiver("audio", { direction: "recvonly" });
    pc.addTransceiver("video", { direction: "recvonly" });

    pc.ontrack = (ev) => {
      if (rtcPC !== pc) return;
      if (ev.track) {
        rtcStream.addTrack(ev.track);
      }
      applyWebRTCMediaTarget();
    };

    pc.onconnectionstatechange = () => {
      if (rtcPC !== pc) return;
      const st = pc.connectionState;
      if (st === "failed" || st === "closed") {
        showToast("WebRTC недоступен — используется HTTP");
        stopWebRTC(true);
      }
    };

    try {
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);

      await new Promise((resolve) => {
        if (pc.iceGatheringState === "complete") {
          resolve();
          return;
        }
        const timer = setTimeout(resolve, 3000);
        const onGather = () => {
          if (pc.iceGatheringState === "complete") {
            clearTimeout(timer);
            pc.removeEventListener("icegatheringstatechange", onGather);
            resolve();
          }
        };
        pc.addEventListener("icegatheringstatechange", onGather);
      });

      const localSDP = pc.localDescription ? pc.localDescription.sdp : offer.sdp;
      const res = await fetch("/api/webrtc/offer", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ type: "offer", sdp: localSDP }),
      });
      if (!res.ok) {
        throw new Error("offer failed");
      }
      const answer = await res.json();
      if (rtcPC !== pc) return;
      await pc.setRemoteDescription(new RTCSessionDescription({ type: "answer", sdp: answer.sdp }));
      applyWebRTCMediaTarget();
      showToast("WebRTC подключён (задержка <1с)");
    } catch (_e) {
      if (rtcPC === pc) {
        showToast("WebRTC недоступен — используется HTTP");
        stopWebRTC(true);
      }
    }
  }

  function applyWebRTCMediaTarget() {
    if (!useWebRTC || !rtcStream || !state) return;
    const isMediaVideo = state.mode === "media" && state.currentTrack && state.currentTrack.kind === "video" && effectiveQuality() !== "audio";
    if (isMediaVideo) {
      if (el.audio.srcObject) {
        el.audio.pause();
        el.audio.srcObject = null;
      }
      el.video.hidden = false;
      el.audioStage.hidden = true;
      el.stage.dataset.kind = "video";
      if (el.video.srcObject !== rtcStream) {
        el.video.srcObject = rtcStream;
      }
      if (state.playing) tryPlay(el.video);
      else el.video.pause();
    } else {
      if (el.video.srcObject) {
        el.video.pause();
        el.video.srcObject = null;
      }
      el.video.hidden = true;
      el.audioStage.hidden = false;
      el.stage.dataset.kind = "audio";
      if (el.audio.srcObject !== rtcStream) {
        el.audio.srcObject = rtcStream;
      }
      if (state.playing) tryPlay(el.audio);
      else el.audio.pause();
    }
  }

  function updateWakeLockUI() {
    if (!el.btnWakeLock) return;
    const supported = Boolean(navigator.wakeLock && typeof navigator.wakeLock.request === "function");
    el.btnWakeLock.hidden = !supported;
    const active = Boolean(wantWakeLock);
    el.btnWakeLock.setAttribute("aria-pressed", active ? "true" : "false");
    el.btnWakeLock.setAttribute("aria-checked", active ? "true" : "false");
    if (el.wakeLockStateVal) {
      el.wakeLockStateVal.textContent = active ? "Вкл" : "Выкл";
    }
  }

  async function requestWakeLock() {
    if (!wantWakeLock || !navigator.wakeLock || typeof navigator.wakeLock.request !== "function") return;
    if (document.hidden || wakeLockSentinel) return;
    try {
      const sentinel = await navigator.wakeLock.request("screen");
      wakeLockSentinel = sentinel;
      sentinel.addEventListener("release", () => {
        if (wakeLockSentinel === sentinel) wakeLockSentinel = null;
      });
    } catch (_e) {}
  }

  function releaseWakeLock() {
    if (wakeLockSentinel) {
      try { wakeLockSentinel.release(); } catch (_e) {}
      wakeLockSentinel = null;
    }
  }

  function updateSubtitlesUI() {
    if (el.btnSubtitles) {
      el.btnSubtitles.hidden = !subtitleAvailable;
      el.btnSubtitles.setAttribute("aria-pressed", wantSubtitles ? "true" : "false");
      el.btnSubtitles.setAttribute("aria-checked", wantSubtitles ? "true" : "false");
    }
    if (el.subtitlesStateVal) {
      el.subtitlesStateVal.textContent = wantSubtitles ? "Вкл" : "Выкл";
    }
    if (el.video && el.video.textTracks && el.video.textTracks.length > 0) {
      el.video.textTracks[0].mode = (subtitleAvailable && wantSubtitles) ? "showing" : "hidden";
    }
  }

  function loadSubtitlesForTrack(track) {
    if (!track || track.kind !== "video" || track.isRemote || !el.videoSubtitles) {
      subtitleTrackID = null;
      subtitleAvailable = false;
      if (el.videoSubtitles) el.videoSubtitles.removeAttribute("src");
      updateSubtitlesUI();
      return;
    }
    if (subtitleTrackID === track.id) {
      updateSubtitlesUI();
      return;
    }
    subtitleTrackID = track.id;
    subtitleAvailable = false;
    el.videoSubtitles.removeAttribute("src");
    updateSubtitlesUI();

    const targetID = track.id;
    fetch(`/api/subtitles/${targetID}`, { method: "HEAD", cache: "no-store" })
      .then((res) => {
        if (subtitleTrackID !== targetID) return;
        if (res.ok) {
          el.videoSubtitles.src = `/api/subtitles/${targetID}`;
          subtitleAvailable = true;
        } else {
          subtitleAvailable = false;
        }
        updateSubtitlesUI();
      })
      .catch(() => {});
  }

  function canUsePCMSyncNow() {
    if (!state) return false;
    if (state.mode === "system-audio") return true;
    if (state.mode === "media" && state.currentTrack && hasFFmpeg) {
      if (state.currentTrack.kind === "audio" || effectiveQuality() === "audio") {
        return true;
      }
    }
    return false;
  }

  function updatePCMSyncUI() {
    if (!el.btnPCMSync) return;
    const avail = canUsePCMSyncNow() && !useWebRTC;
    el.btnPCMSync.hidden = !avail;
    el.btnPCMSync.setAttribute("aria-pressed", wantPCMSync ? "true" : "false");
    el.btnPCMSync.setAttribute("aria-checked", wantPCMSync ? "true" : "false");
    if (el.pcmSyncStateVal) {
      el.pcmSyncStateVal.textContent = wantPCMSync ? "Вкл" : "Выкл";
    }
  }

  function ensurePCMAudioGraph() {
    const AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return false;
    if (!audioCtx) {
      audioCtx = new AC();
      analyser = audioCtx.createAnalyser();
      analyser.fftSize = 128;
      analyser.smoothingTimeConstant = 0.82;
      analyserData = new Uint8Array(analyser.frequencyBinCount);
    }
    if (!pcmGainNode) {
      pcmGainNode = audioCtx.createGain();
      ensureEqChain();
      if (eqNodes.length) {
        pcmGainNode.connect(eqNodes[0]);
        eqNodes[eqNodes.length - 1].connect(analyser);
      } else {
        pcmGainNode.connect(analyser);
      }
      analyser.connect(audioCtx.destination);
    }
    if (audioCtx.state === "suspended") {
      audioCtx.resume().catch(() => {});
    }
    applyLocalVolume();
    return true;
  }

  function flushPCMSources() {
    pcmNextPlayTime = 0;
    const list = pcmSources;
    pcmSources = [];
    for (let i = 0; i < list.length; i++) {
      try { list[i].stop(); } catch (_e) {}
    }
  }

  function stopPCMSync(fallbackToAudio) {
    const wasActive = pcmActive || pcmWS !== null;
    pcmActive = false;
    flushPCMSources();
    if (pcmWS) {
      try {
        pcmWS.onclose = null;
        pcmWS.onerror = null;
        pcmWS.onmessage = null;
        pcmWS.close();
      } catch (_e) {}
      pcmWS = null;
    }
    if (fallbackToAudio && wasActive && state && state.playing) {
      if (state.mode === "system-audio") {
        setupSystemAudioStream();
      } else {
        syncMediaPlayback(true);
      }
    }
  }

  function handlePCMFrame(buf) {
    if (!pcmActive || !audioCtx || !pcmGainNode || buf.byteLength <= 12) return;
    const view = new DataView(buf);
    const playAtLow = view.getUint32(0, true);
    const playAtHigh = view.getUint32(4, true);
    const playAtServerMs = playAtHigh * 4294967296 + playAtLow;
    const frameSR = view.getUint32(8, true) || pcmSampleRate || 48000;
    const channels = pcmChannels || 2;
    const sampleBytes = buf.byteLength - 12;
    const totalSamples = Math.floor(sampleBytes / 2);
    const frameCount = Math.floor(totalSamples / channels);
    if (frameCount <= 0) return;

    const audioBuf = audioCtx.createBuffer(channels, frameCount, frameSR);
    const int16 = new Int16Array(buf, 12, frameCount * channels);
    for (let ch = 0; ch < channels; ch++) {
      const out = audioBuf.getChannelData(ch);
      for (let i = 0; i < frameCount; i++) {
        out[i] = int16[i * channels + ch] / 32768.0;
      }
    }

    const outLatSec = (typeof audioCtx.outputLatency === "number" && audioCtx.outputLatency > 0 && audioCtx.outputLatency < 0.5)
      ? audioCtx.outputLatency
      : 0;
    const targetLeadSec = (playAtServerMs - nowServerMs()) / 1000 - outLatSec - (localSyncOffsetMs / 1000);
    const idealWhen = audioCtx.currentTime + targetLeadSec;
    if (idealWhen < audioCtx.currentTime + 0.015) {
      return;
    }

    let targetWhen = idealWhen;
    let rate = 1.0;
    const drift = pcmNextPlayTime > 0 ? (pcmNextPlayTime - idealWhen) : 0;
    if (pcmNextPlayTime === 0 || Math.abs(drift) > 0.080) {
      targetWhen = idealWhen;
      rate = 1.0;
    } else {
      targetWhen = pcmNextPlayTime;
      if (Math.abs(drift) > 0.003) {
        rate = Math.max(0.985, Math.min(1.015, 1 + drift * 0.5));
      }
    }

    const errMs = Math.round((targetWhen - idealWhen) * 1000);
    lastSyncErrMs = errMs;
    updateSyncReadout();

    const src = audioCtx.createBufferSource();
    src.buffer = audioBuf;
    src.playbackRate.value = rate;
    src.connect(pcmGainNode);
    pcmSources.push(src);
    src.onended = () => {
      const idx = pcmSources.indexOf(src);
      if (idx >= 0) pcmSources.splice(idx, 1);
    };
    src.start(targetWhen);
    pcmNextPlayTime = targetWhen + (audioBuf.duration / rate);
  }

  function startPCMSync() {
    if (pcmWS || !canUsePCMSyncNow() || !wantPCMSync || !userUnlocked || useWebRTC || !state || !state.playing) {
      return false;
    }
    if (!ensurePCMAudioGraph()) return false;

    resetMediaElement(el.audio);
    resetMediaElement(el.video);
    el.video.hidden = true;
    el.audioStage.hidden = false;
    el.stage.dataset.kind = "audio";
    el.joinOverlay.hidden = true;

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    let ws;
    try {
      ws = new WebSocket(`${proto}//${window.location.host}/ws/pcm`);
    } catch (_e) {
      return false;
    }
    ws.binaryType = "arraybuffer";
    pcmWS = ws;
    pcmActive = true;
    pcmNextPlayTime = 0;

    ws.onmessage = (ev) => {
      if (pcmWS !== ws) return;
      if (typeof ev.data === "string") {
        try {
          const msg = JSON.parse(ev.data);
          if (msg && msg.type === "config") {
            if (msg.sampleRate) pcmSampleRate = Number(msg.sampleRate) || 48000;
            if (msg.channels) pcmChannels = Number(msg.channels) || 2;
          } else if (msg && msg.type === "flush") {
            flushPCMSources();
          }
        } catch (_e) {}
        return;
      }
      if (ev.data instanceof ArrayBuffer) {
        handlePCMFrame(ev.data);
      }
    };
    ws.onerror = () => {
      if (pcmWS === ws) {
        stopPCMSync(true);
      }
    };
    ws.onclose = () => {
      if (pcmWS === ws) {
        stopPCMSync(true);
      }
    };
    return true;
  }

  function syncMediaPlayback(forceResync = false) {
    if (!state) return;

    updatePCMSyncUI();

    if (useWebRTC && webrtcEnabled && typeof RTCPeerConnection !== "undefined") {
      stopPCMSync(false);
      if (!rtcPC) {
        startWebRTC();
      } else {
        applyWebRTCMediaTarget();
      }
      return;
    }

    if (wantPCMSync && canUsePCMSyncNow() && userUnlocked && state.playing) {
      if (pcmWS || startPCMSync()) {
        return;
      }
    } else if (pcmWS) {
      stopPCMSync(false);
    }

    if (state.mode === "system-audio") {
      setupSystemAudioStream();
      return;
    }

    const track = state.currentTrack;
    if (!track) {
      resetMediaElement(el.audio);
      resetMediaElement(el.video);
      loadSubtitlesForTrack(null);
      currentTrackID = null;
      return;
    }

    loadSubtitlesForTrack(track);

    const effQuality = effectiveQuality();
    const isVideo = track.kind === "video" && effQuality !== "audio";
    const active = isVideo ? el.video : el.audio;
    const inactive = isVideo ? el.audio : el.video;

    resetMediaElement(inactive);

    el.video.hidden = !isVideo;
    el.audioStage.hidden = isVideo;
    el.stage.dataset.kind = isVideo ? "video" : "audio";

    const targetPos = expectedPosition();
    const isLive = Boolean(track.isLive);
    const needsTranscode = (track.needsTranscode || state.transcodeEnabled || effQuality !== "original") && hasFFmpeg;
    const trackChanged = currentTrackID !== track.id || currentMode !== state.mode;
    const qualityChanged = currentQuality !== effQuality;

    // Detect host seek/jump while playing a transcoded stream
    let transcodedSeekNeeded = false;
    if (!isLive && !trackChanged && !qualityChanged && needsTranscode && active.dataset.transcoded === "1" && (Date.now() - lastMediaLoadMs > 6000)) {
      const offset = Number(active.dataset.transcodeOffset || "0");
      const actualPos = offset + (active.currentTime || 0);
      const targetLocal = targetPos - offset;
      if (active.readyState >= 1 && Math.abs(actualPos - targetPos) > 2.5 && !(targetLocal >= 0 && isTimeBuffered(active, targetLocal))) {
        transcodedSeekNeeded = true;
      }
    }

    if (trackChanged || qualityChanged || (needsTranscode && (forceResync || transcodedSeekNeeded))) {
      currentTrackID = track.id;
      currentMode = state.mode;
      currentQuality = effQuality;
      lastMediaLoadMs = Date.now();
      const myToken = ++activeLoadToken;

      // Hard-reset element first so old cached/buffered track is dropped immediately
      resetMediaElement(active);

      const startGrid = isLive ? 0 : (targetPos < 3.0 ? 0 : Math.floor(targetPos));
      const cacheBust = `v=${state.version}&t=${Date.now()}`;
      const srcUrl = needsTranscode
        ? `/api/media/${track.id}?transcode=1&quality=${encodeURIComponent(effQuality)}&start=${startGrid.toFixed(1)}&${cacheBust}`
        : `/api/media/${track.id}?quality=original&${cacheBust}`;
      active.dataset.transcoded = needsTranscode ? "1" : "0";
      active.dataset.transcodeOffset = needsTranscode ? String(startGrid) : "0";
      active.src = srcUrl;
      active.load();

      active.addEventListener("canplay", () => {
        if (myToken !== activeLoadToken) return;
        if (userUnlocked && state && state.playing && active.paused) {
          tryPlay(active);
        }
      }, { once: true });

      if (!needsTranscode) {
        const seekOnceReady = () => {
          if (myToken !== activeLoadToken || !state || !state.currentTrack || state.currentTrack.id !== track.id) {
            return;
          }
          if (Number.isFinite(active.duration) && active.duration > 0) {
            reportDuration(track.id, active.duration);
          }
          if (isLive) return;
          const target = expectedPosition();
          const dur = Number.isFinite(active.duration) && active.duration > 0 ? active.duration : (track.duration || 0);
          if (target > 0.4 && (dur <= 0 || target < dur - 0.6)) {
            try { active.currentTime = target; } catch (_e) {}
          }
        };
        active.addEventListener("loadedmetadata", seekOnceReady, { once: true });
      }
    } else if (!needsTranscode) {
      if (isLive) {
        // Live streams have no seekable timeline offset
      } else {
        const dur = track.duration > 0
          ? track.duration
          : (Number.isFinite(active.duration) && active.duration > 0 ? active.duration : 0);
        const atEnd = active.ended || (dur > 0 && targetPos >= dur - 0.5);

        if (atEnd) {
          // Never seek to EOF or restart a finished cached track; fetch fresh state from server instead
          if (state.playing && Date.now() - lastEndFetchMs > 1200) {
            lastEndFetchMs = Date.now();
            fetchState();
          }
          return;
        }

        const drift = Math.abs((active.currentTime || 0) - targetPos);
        if (forceResync || drift > 1.35) {
          if (active.readyState >= 1) {
            const safeTarget = dur > 1 ? Math.min(targetPos, dur - 0.6) : targetPos;
            try { active.currentTime = Math.max(0, safeTarget); } catch (_e) {}
          }
        }
      }
    }

    const targetRate = state.rate || 1;
    const pllSteering = Math.abs(active.playbackRate - targetRate) <= 0.12 && active.readyState >= 2 && !active.paused && !isLive;
    if (!pllSteering && Math.abs(active.playbackRate - targetRate) > 0.01) {
      active.playbackRate = targetRate;
    }

    if (state.playing) {
      if (active.ended) {
        if (Date.now() - lastEndFetchMs > 1200) {
          lastEndFetchMs = Date.now();
          fetchState();
        }
        return;
      }
      if (active.paused) {
        tryPlay(active);
      }
    } else {
      if (!active.paused) {
        active.pause();
      }
      el.joinOverlay.hidden = true;
    }
  }

  function reportDuration(trackId, duration) {
    if (!Number.isFinite(duration) || duration <= 0) return;
    fetch("/api/client/metadata", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ trackId, duration }),
    }).catch(() => {});
  }

  function reportEnded(trackId) {
    fetch("/api/client/metadata", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ trackId, ended: true }),
    }).catch(() => {});
  }

  function renderUI() {
    if (!state) return;

    el.viewerCount.textContent = String(state.viewers || 0);
    el.stage.dataset.playing = state.playing ? "true" : "false";
    el.pausedBanner.hidden = state.playing;

    if (state.mode === "system-audio") {
      el.trackTitle.textContent = state.streamTitle || "Системный звук";
      el.trackArtist.textContent = state.systemAudioDevice || "Захват системного аудио";
      el.trackKindTag.textContent = "SYSTEM AUDIO";
      el.discMonogram.textContent = "LIVE";
      el.stageSubtitle.textContent = state.systemAudioDevice || "Прямая трансляция звука с хоста";
      el.scrubRow.hidden = true;
      el.queueHeading.textContent = "Прямой поток";
      el.queueSummary.textContent = "Режим системного звука";
      el.queueSearchWrap.hidden = true;
      el.mediaHlsBar.hidden = true;
      el.queueList.hidden = true;
      el.sysaudioInfo.hidden = false;
      el.sysDeviceName.textContent = state.systemAudioDevice || "По умолчанию";
      const isWav = state.systemAudioFormat === "wav";
      el.sysStreamKey.textContent = isWav ? "WAV-поток без FFmpeg (VLC / ПК / браузер)" : "MP3-поток (VLC / ПК / Android)";
      el.sysStreamCode.textContent = state.systemAudioUrl || (isWav ? "/stream/live.wav" : "/stream/live.mp3");
      el.sysHlsRow.hidden = !state.hlsReady;
      setMediaControlAvailability(false);
    } else {
      const track = state.currentTrack;
      el.scrubRow.hidden = false;
      el.queueHeading.textContent = "Очередь эфира";
      el.queueSearchWrap.hidden = false;
      el.mediaHlsBar.hidden = !(state.mediaHlsEnabled || mediaHlsEnabled);
      el.queueList.hidden = false;
      el.sysaudioInfo.hidden = true;
      setMediaControlAvailability(true);

      if (track) {
        el.trackTitle.textContent = track.title;
        el.trackArtist.textContent = [track.artist, track.album].filter(Boolean).join(" • ");
        el.trackKindTag.textContent = track.kind === "video" ? "VIDEO" : "AUDIO";
        el.discMonogram.textContent = makeMonogram(track.title);
        el.stageSubtitle.textContent = track.artist || track.fileName;
        updateDiscCover(track);
      } else {
        el.trackTitle.textContent = "Плейлист пуст";
        el.trackArtist.textContent = "";
        el.trackKindTag.textContent = "EMPTY";
        updateDiscCover(null);
      }
      renderQueue();
      renderRequests();
    }

    // Host control state
    setIconHidden(el.ctrlIconPlay, state.playing);
    setIconHidden(el.ctrlIconPause, !state.playing);
    setIconHidden(el.playerIconPlay, state.playing);
    setIconHidden(el.playerIconPause, !state.playing);
    if (el.playerPlayPause) {
      el.playerPlayPause.setAttribute("aria-label", state.playing ? "Пауза" : "Играть");
      el.playerPlayPause.title = state.playing ? "Пауза (Пробел)" : "Играть (Пробел)";
    }
    el.ctrlShuffle.setAttribute("aria-pressed", state.shuffle ? "true" : "false");
    bindMediaSessionHandlers();
    updateMediaSessionMetadata();

    const repeatLabels = { off: "Повтор: выкл", all: "Повтор: все", one: "Повтор: 1" };
    el.ctrlRepeatLabel.textContent = repeatLabels[state.repeat] || "Повтор";
    el.ctrlRepeat.setAttribute("aria-pressed", state.repeat !== "off" ? "true" : "false");
    el.rateSelect.value = String(state.rate || 1);

    // Quality controls
    const srvQuality = state.quality || "original";
    el.qualitySelect.value = srvQuality;
    el.qualitySelect.disabled = !hasFFmpeg || state.mode === "system-audio";
    el.qualitySelect.title = hasFFmpeg
      ? "Качество трансляции по умолчанию для всех зрителей"
      : "Установите ffmpeg на сервере для снижения качества";
    if (el.stageMenuQualityRow) {
      el.stageMenuQualityRow.hidden = !hasFFmpeg || state.mode === "system-audio";
    }
    if (el.localQuality) {
      el.localQuality.value = manualQuality || "auto";
      updateAutoQualityLabel();
    }
    if (el.eqCard) {
      el.eqCard.hidden = state.mode === "system-audio";
    }
    if (el.btnExportPlaylist) {
      el.btnExportPlaylist.hidden = !(state.mode === "media" && Array.isArray(state.queue) && state.queue.length > 0);
    }
    updatePCMSyncUI();
    updateSubtitlesUI();
    updateWakeLockUI();

    const effQ = effectiveQuality();
    const qualityNames = { "720p": "720p", "480p": "480p", "360p": "360p", audio: "ТОЛЬКО ЗВУК" };
    if (effQ !== "original" && state.mode === "media") {
      el.serverQualityTag.textContent = qualityNames[effQ] || effQ;
      el.serverQualityTag.hidden = false;
    } else {
      el.serverQualityTag.hidden = true;
    }

    // Server master volume & mute
    const srvVol = typeof state.volume === "number" ? state.volume : 100;
    const srvMuted = Boolean(state.muted);
    el.ctrlServerMute.setAttribute("aria-pressed", srvMuted ? "true" : "false");
    setIconHidden(el.srvIconVolOn, srvMuted || srvVol === 0);
    setIconHidden(el.srvIconVolOff, !(srvMuted || srvVol === 0));
    if (!isDraggingHostVolume) {
      el.hostVolume.value = String(srvVol);
      el.hostVolume.setAttribute("aria-valuetext", srvMuted ? "Без звука" : `${srvVol}%`);
      syncSliderCSS(el.hostVolume);
      el.hostVolumeVal.textContent = srvMuted ? "0%" : `${srvVol}%`;
    }
    if (srvMuted) {
      el.serverVolTag.textContent = "Звук выкл. хостом";
      el.serverVolTag.hidden = false;
    } else if (srvVol < 100) {
      el.serverVolTag.textContent = `Эфир: ${srvVol}%`;
      el.serverVolTag.hidden = false;
    } else {
      el.serverVolTag.hidden = true;
    }
    applyLocalVolume();

    // Queue badges
    el.queueBadges.innerHTML = "";
    if (state.shuffle) {
      const b = document.createElement("span");
      b.className = "q-badge";
      b.textContent = "SHUFFLE";
      el.queueBadges.append(b);
    }
    if (state.repeat === "one") {
      const b = document.createElement("span");
      b.className = "q-badge";
      b.textContent = "REPEAT 1";
      el.queueBadges.append(b);
    } else if (state.repeat === "all") {
      const b = document.createElement("span");
      b.className = "q-badge";
      b.textContent = "REPEAT ALL";
      el.queueBadges.append(b);
    }

    updateClockDisplays();
  }

  function setMediaControlAvailability(enabled) {
    const ids = [
      el.ctrlShuffle, el.ctrlRepeat, el.ctrlPrev, el.ctrlBack30,
      el.ctrlBack10, el.ctrlFwd10, el.ctrlFwd30, el.ctrlNext, el.ctrlRestart,
    ];
    for (const btn of ids) {
      btn.setAttribute("aria-disabled", enabled ? "false" : "true");
      btn.style.opacity = enabled ? "1" : "0.4";
    }
    el.playerPrev.disabled = !enabled;
    el.playerNext.disabled = !enabled;
    el.rateSelect.disabled = !enabled;
  }

  function renderQueue() {
    if (!state || !Array.isArray(state.queue)) return;
    const total = state.queue.length;
    const posNum = total > 0 ? state.cursor + 1 : 0;
    el.queueSummary.textContent = `Трек ${posNum} из ${total}`;

    const q = queueFilter.trim().toLowerCase();
    const votesByTrack = votesByTrackMap();
    const frag = document.createDocumentFragment();

    state.queue.forEach((item, idx) => {
      if (q) {
        const hay = `${item.title} ${item.artist || ""} ${item.fileName}`.toLowerCase();
        if (!hay.includes(q)) return;
      }

      const isActive = state.currentTrack && item.id === state.currentTrack.id;
      const canClick = hasActiveControls();
      const row = document.createElement("div");
      row.className = `queue-item${isActive ? " active" : ""}`;
      row.setAttribute("role", "listitem");

      const mainNode = document.createElement(canClick ? "button" : "div");
      if (canClick) mainNode.type = "button";
      mainNode.className = `queue-main${canClick ? " clickable" : ""}`;

      const idxSpan = document.createElement("span");
      idxSpan.className = "queue-idx tabular";
      idxSpan.textContent = isActive ? "▶" : String(idx + 1);

      const textWrap = document.createElement("span");
      textWrap.className = "queue-text";

      const titleSpan = document.createElement("span");
      titleSpan.className = "queue-item-title";
      titleSpan.textContent = item.title;

      const subSpan = document.createElement("span");
      subSpan.className = "queue-item-sub";
      subSpan.textContent = item.artist || (item.kind === "video" ? "Видео" : "Аудио");

      textWrap.append(titleSpan, subSpan);

      const durSpan = document.createElement("span");
      durSpan.className = "queue-dur tabular";
      durSpan.textContent = item.isLive ? "LIVE" : (item.duration > 0 ? formatTime(item.duration) : "--:--");

      mainNode.append(idxSpan, textWrap, durSpan);
      if (canClick) {
        mainNode.addEventListener("click", () => sendControl("select", { trackId: item.id }));
      }

      // Голосование за трек: 👍 +1 / 👎 −1 (вне <button>, корректная вёрстка)
      const reqInfo = votesByTrack.get(item.id);
      const score = reqInfo ? (typeof reqInfo.score === "number" ? reqInfo.score : (reqInfo.votes || 0)) : 0;
      const mine = myVotes[item.id] || 0;

      const voteWrap = document.createElement("div");
      voteWrap.className = "queue-votes";

      const upBtn = document.createElement("button");
      upBtn.type = "button";
      upBtn.className = `queue-vote-btn${mine === 1 ? " is-up" : ""}`;
      upBtn.title = "Нравится (+1 балл)";
      upBtn.setAttribute("aria-label", `Лайк за трек ${item.title}`);
      upBtn.textContent = "👍";
      upBtn.addEventListener("click", () => castTrackVote(item.id, 1));

      const scoreSpan = document.createElement("span");
      scoreSpan.className = `queue-score tabular${score > 0 ? " pos" : (score < 0 ? " neg" : "")}`;
      scoreSpan.textContent = score > 0 ? `+${score}` : String(score);

      const downBtn = document.createElement("button");
      downBtn.type = "button";
      downBtn.className = `queue-vote-btn${mine === -1 ? " is-down" : ""}`;
      downBtn.title = "Не нравится (−1 балл)";
      downBtn.setAttribute("aria-label", `Дизлайк за трек ${item.title}`);
      downBtn.textContent = "👎";
      downBtn.addEventListener("click", () => castTrackVote(item.id, -1));

      voteWrap.append(upBtn, scoreSpan, downBtn);
      if (canClick) {
        const delBtn = document.createElement("button");
        delBtn.type = "button";
        delBtn.className = "queue-vote-btn queue-del-btn";
        delBtn.title = "Удалить из очереди";
        delBtn.setAttribute("aria-label", `Удалить трек ${item.title}`);
        delBtn.textContent = "✕";
        delBtn.addEventListener("click", () => removeQueueTrack(item.id));
        voteWrap.append(delBtn);
      }
      row.append(mainNode, voteWrap);
      frag.append(row);
    });

    el.queueList.innerHTML = "";
    el.queueList.append(frag);
  }

  async function removeQueueTrack(trackId) {
    try {
      const res = await fetch("/api/host/media/remove", {
        method: "POST",
        headers: authHeaders(),
        body: JSON.stringify({ trackId }),
      });
      if (!res.ok) {
        showToast("Не удалось удалить трек");
        return;
      }
      const snap = await res.json();
      applySnapshot(snap);
      showToast("Удалено из очереди");
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function addRemoteMediaURL(playNow) {
    if (!el.addUrlInput) return;
    const rawUrl = el.addUrlInput.value.trim();
    if (!rawUrl) {
      showToast("Вставьте ссылку на поток, радио, ТВ или YouTube");
      return;
    }
    showToast("Загружаю ссылку…");
    try {
      const res = await fetch("/api/host/media/add-url", {
        method: "POST",
        headers: authHeaders(),
        body: JSON.stringify({ url: rawUrl, playNow: Boolean(playNow) }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        showToast((data && data.error) ? data.error : "Не удалось добавить ссылку");
        return;
      }
      el.addUrlInput.value = "";
      if (data.state) applySnapshot(data.state);
      showToast(`Добавлено в эфир: ${data.added || 1}`);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function uploadLocalMediaFiles() {
    if (!el.uploadFilesInput || !el.uploadFilesInput.files || el.uploadFilesInput.files.length === 0) {
      showToast("Выберите аудио или видео файлы");
      return;
    }
    const fd = new FormData();
    for (let i = 0; i < el.uploadFilesInput.files.length; i++) {
      fd.append("files", el.uploadFilesInput.files[i]);
    }
    const headers = { "X-Client-Id": clientId };
    if (queryToken) headers["X-Control-Token"] = queryToken;
    showToast("Загружаю файлы на сервер…");
    try {
      const res = await fetch("/api/host/media/upload", {
        method: "POST",
        headers,
        body: fd,
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        showToast((data && data.error) ? data.error : "Ошибка загрузки файлов");
        return;
      }
      el.uploadFilesInput.value = "";
      if (data.state) applySnapshot(data.state);
      showToast(`Загружено файлов: ${data.added || 1}`);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function addServerPaths(paths, playNow) {
    if (!paths || paths.length === 0) return;
    try {
      const res = await fetch("/api/host/media/add-path", {
        method: "POST",
        headers: authHeaders(),
        body: JSON.stringify({ paths, playNow: Boolean(playNow) }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        showToast((data && data.error) ? data.error : "Не удалось добавить путь");
        return;
      }
      if (data.state) applySnapshot(data.state);
      showToast(`Добавлено с сервера: ${data.added || paths.length}`);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  let fsCurrentDir = "";
  let fsParentDir = "";
  let fsSelectedPaths = {};

  function updateFSSelectedButton() {
    if (!el.btnFSAddSelected) return;
    const count = Object.keys(fsSelectedPaths).length;
    el.btnFSAddSelected.textContent = `Добавить выбранные (${count})`;
    el.btnFSAddSelected.disabled = count === 0;
  }

  function closeFSBrowser() {
    if (el.fsModal) el.fsModal.hidden = true;
  }

  function formatFileSize(bytes) {
    if (!bytes || bytes <= 0) return "";
    if (bytes >= 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} ГБ`;
    if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} МБ`;
    return `${Math.max(1, Math.round(bytes / 1024))} КБ`;
  }

  async function openFSBrowser(dirPath) {
    if (!el.fsModal || !el.fsList) return;
    el.fsModal.hidden = false;
    el.fsList.innerHTML = "<div class='fs-meta' style='padding:14px;'>Загрузка…</div>";
    try {
      const qs = new URLSearchParams();
      if (dirPath) qs.set("path", dirPath);
      if (queryToken) qs.set("token", queryToken);
      const res = await fetch(`/api/host/fs/list?${qs.toString()}`, {
        headers: authHeaders(),
        cache: "no-store",
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        el.fsList.innerHTML = "";
        showToast((data && data.error) ? data.error : "Не удалось открыть папку");
        return;
      }
      renderFSBrowser(data);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  function renderFSBrowser(data) {
    fsCurrentDir = data.path || "";
    fsParentDir = data.parent || "";
    if (el.fsCurrentPath) {
      el.fsCurrentPath.textContent = fsCurrentDir === "__roots__" ? "Диски и папки" : fsCurrentDir;
    }
    if (el.btnFSUp) {
      el.btnFSUp.disabled = !fsParentDir;
    }
    if (el.btnFSPickDir) {
      el.btnFSPickDir.disabled = !fsCurrentDir || fsCurrentDir === "__roots__";
    }

    if (el.fsShortcuts) {
      el.fsShortcuts.innerHTML = "";
      const sc = Array.isArray(data.shortcuts) ? data.shortcuts : [];
      for (let i = 0; i < sc.length; i++) {
        const item = sc[i];
        const b = document.createElement("button");
        b.type = "button";
        b.className = "fs-shortcut-btn";
        b.textContent = item.name;
        b.addEventListener("click", () => openFSBrowser(item.path));
        el.fsShortcuts.append(b);
      }
    }

    el.fsList.innerHTML = "";
    const entries = Array.isArray(data.entries) ? data.entries : [];
    if (entries.length === 0) {
      const empty = document.createElement("div");
      empty.className = "fs-meta";
      empty.style.padding = "14px";
      empty.textContent = "В этой папке нет поддерживаемых медиафайлов или подпапок.";
      el.fsList.append(empty);
      return;
    }

    const frag = document.createDocumentFragment();
    for (let i = 0; i < entries.length; i++) {
      const ent = entries[i];
      const row = document.createElement("div");
      row.className = "fs-row";
      row.setAttribute("role", "listitem");

      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = Boolean(fsSelectedPaths[ent.path]);
      cb.addEventListener("change", () => {
        if (cb.checked) fsSelectedPaths[ent.path] = true;
        else delete fsSelectedPaths[ent.path];
        updateFSSelectedButton();
      });

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "fs-item-btn";
      const icon = ent.isDir ? "📁 " : (ent.kind === "video" ? "🎬 " : (ent.kind === "playlist" ? "📋 " : "🎵 "));
      btn.textContent = icon + ent.name;
      btn.title = ent.path;
      btn.addEventListener("click", () => {
        if (ent.isDir) {
          openFSBrowser(ent.path);
        } else {
          if (el.addPathInput) el.addPathInput.value = ent.path;
          closeFSBrowser();
        }
      });

      row.append(cb, btn);
      if (ent.isDir) {
        const useBtn = document.createElement("button");
        useBtn.type = "button";
        useBtn.className = "fs-shortcut-btn";
        useBtn.textContent = "Выбрать";
        useBtn.addEventListener("click", () => {
          if (el.addPathInput) el.addPathInput.value = ent.path;
          closeFSBrowser();
        });
        row.append(useBtn);
      } else {
        const meta = document.createElement("span");
        meta.className = "fs-meta tabular";
        meta.textContent = formatFileSize(ent.size);
        row.append(meta);
      }
      frag.append(row);
    }
    el.fsList.append(frag);
    updateFSSelectedButton();
  }

  function addServerLocalPath() {
    if (!el.addPathInput) return;
    const p = el.addPathInput.value.trim();
    if (!p) {
      showToast("Укажите путь к файлу или папке на сервере");
      return;
    }
    addServerPaths([p], false).then(() => {
      el.addPathInput.value = "";
    });
  }

  function votesByTrackMap() {
    const map = new Map();
    const list = (state && Array.isArray(state.requests)) ? state.requests : [];
    for (const req of list) {
      if (req && typeof req.trackId === "number") map.set(req.trackId, req);
    }
    return map;
  }

  async function castTrackVote(trackId, vote) {
    const prev = myVotes[trackId] || 0;
    const nextMine = prev === vote ? 0 : vote;
    try {
      const res = await fetch("/api/requests", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Client-Id": clientId },
        body: JSON.stringify({ trackId, vote }),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        showToast(err.error || "Не удалось отправить голос");
        return;
      }
      if (nextMine === 0) {
        delete myVotes[trackId];
      } else {
        myVotes[trackId] = nextMine;
      }
      const snap = await res.json();
      applySnapshot(snap);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function loadMyVotes() {
    try {
      const res = await fetch(`/api/requests?clientId=${encodeURIComponent(clientId)}&t=${Date.now()}`, {
        headers: { "X-Client-Id": clientId },
        cache: "no-store",
      });
      if (!res.ok) return;
      const data = await res.json();
      if (data && data.myVotes && typeof data.myVotes === "object") {
        myVotes = data.myVotes;
        renderQueue();
      }
    } catch (_e) {}
  }

  function renderRequests() {
    if (!el.navRequestsLink) return;
    const list = (state && Array.isArray(state.requests)) ? state.requests : [];
    const allowed = hasActiveControls();
    el.navRequestsLink.hidden = !allowed;
    if (allowed) {
      el.navRequestsLink.textContent = list.length > 0 ? `Голосование (${list.length})` : "Голосование";
    }
  }

  function updateClockDisplays() {
    if (!state) return;

    const uptimeSec = Math.max(0, (nowServerMs() - state.startedAtMs) / 1000);
    el.streamUptime.textContent = `В эфире ${formatTime(uptimeSec)}`;

    if (state.mode === "system-audio" || (state.currentTrack && state.currentTrack.isLive)) {
      el.timeDisplay.textContent = state.playing ? "LIVE" : "ПАУЗА";
      el.livePill.dataset.state = state.playing ? "live" : "paused";
      el.livePillText.textContent = state.playing ? "В ЭФИРЕ" : "ПАУЗА";
      if (el.scrubRow) el.scrubRow.hidden = true;
      return;
    }
    if (el.scrubRow && state.mode === "media") {
      el.scrubRow.hidden = false;
    }

    const pos = expectedPosition();
    const active = activeMediaEl();
    const dur = (state.currentTrack && state.currentTrack.duration > 0)
      ? state.currentTrack.duration
      : (Number.isFinite(active.duration) && active.duration > 0 ? active.duration : 0);

    el.timeDisplay.textContent = dur > 0
      ? `${formatTime(pos)} / ${formatTime(dur)}`
      : formatTime(pos);

    if (!isScrubbing) {
      el.hostSeek.max = String(dur > 0 ? dur : Math.max(100, pos));
      el.hostSeek.value = String(pos);
      syncSliderCSS(el.hostSeek);
      el.scrubCurrent.textContent = formatTime(pos);
      el.scrubTotal.textContent = dur > 0 ? formatTime(dur) : "--:--";
    }

    if (!state.playing) {
      el.livePill.dataset.state = "paused";
      el.livePillText.textContent = "ПАУЗА";
    } else {
      const drift = active.dataset.transcoded === "1" ? 0 : Math.abs((active.currentTime || 0) - pos);
      if (drift > 2.5 && !active.paused) {
        el.livePill.dataset.state = "behind";
        el.livePillText.textContent = "ВЕРНУТЬСЯ В ЭФИР";
      } else {
        el.livePill.dataset.state = "live";
        el.livePillText.textContent = "В ЭФИРЕ";
      }
    }
  }

  function authHeaders() {
    const headers = {
      "Content-Type": "application/json",
      "X-Client-Id": clientId,
    };
    if (queryToken) headers["X-Control-Token"] = queryToken;
    return headers;
  }

  async function sendControl(action, extra = {}) {
    try {
      const res = await fetch("/api/control/action", {
        method: "POST",
        headers: authHeaders(),
        body: JSON.stringify({ action, ...extra }),
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        showToast(err.error || "Нет доступа к управлению");
        return;
      }
      const next = await res.json();
      applySnapshot(next);
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function setViewerPermission(targetClientId, allow) {
    try {
      const res = await fetch("/api/host/viewers/permission", {
        method: "POST",
        headers: authHeaders(),
        body: JSON.stringify({ clientId: targetClientId, allow }),
      });
      if (!res.ok) {
        showToast("Не удалось обновить права зрителя");
        return;
      }
      const data = await res.json();
      renderViewers(data.viewers || []);
      showToast(allow ? "Управление выдано зрителю" : "Управление отозвано");
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function revokeAllViewers() {
    try {
      const res = await fetch("/api/host/viewers/revoke-all", {
        method: "POST",
        headers: authHeaders(),
      });
      if (!res.ok) {
        showToast("Не удалось отозвать права");
        return;
      }
      const data = await res.json();
      renderViewers(data.viewers || []);
      showToast("Управление отозвано у всех зрителей");
    } catch (_e) {
      showToast("Ошибка связи с сервером");
    }
  }

  async function fetchHostViewers() {
    if (!isHost || !isControlRoute) return;
    try {
      const url = queryToken ? `/api/host/viewers?token=${encodeURIComponent(queryToken)}` : "/api/host/viewers";
      const res = await fetch(url, { cache: "no-store" });
      if (res.ok) {
        const data = await res.json();
        renderViewers(data.viewers || []);
      }
    } catch (_e) {}
  }

  function renderViewers(list) {
    viewersCache = Array.isArray(list) ? list : [];
    const grantedCount = viewersCache.filter((v) => v.canControl).length;
    el.btnRevokeAll.hidden = grantedCount === 0;

    el.viewersList.innerHTML = "";
    if (viewersCache.length === 0) {
      const p = document.createElement("p");
      p.className = "viewers-empty";
      p.textContent = "Пока никто из сети не подключился. Отправьте ссылку зрителям, чтобы выдать им доступ.";
      el.viewersList.append(p);
      return;
    }

    const frag = document.createDocumentFragment();
    viewersCache.forEach((v) => {
      const row = document.createElement("div");
      row.className = `viewer-row${v.canControl ? " granted" : ""}`;
      row.setAttribute("role", "listitem");

      const info = document.createElement("div");
      info.className = "viewer-row-info";

      const title = document.createElement("div");
      title.className = "viewer-row-title";

      const num = document.createElement("span");
      num.className = "viewer-num tabular";
      num.textContent = `#${v.shortId}`;

      const label = document.createElement("span");
      label.textContent = v.name || v.device || "Зритель";

      title.append(num, label);
      if (v.canControl) {
        const tag = document.createElement("span");
        tag.className = "viewer-status-tag";
        tag.textContent = "УПРАВЛЯЕТ";
        title.append(tag);
      }

      const sub = document.createElement("span");
      sub.className = "viewer-row-sub tabular";
      sub.textContent = v.name
        ? `${v.device || "Устройство"} · ${v.ip}`
        : v.ip;

      info.append(title, sub);

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "grant-btn";
      btn.setAttribute("aria-pressed", v.canControl ? "true" : "false");
      btn.textContent = v.canControl ? "Забрать" : "Выдать";
      btn.addEventListener("click", () => setViewerPermission(v.clientId, !v.canControl));

      row.append(info, btn);
      frag.append(row);
    });

    el.viewersList.append(frag);
  }

  function applySnapshot(snap) {
    if (state && state.startedAtMs === snap.startedAtMs && snap.version < lastStateVersion) {
      return;
    }
    const prevTokenless = tokenlessGranted;
    if (typeof snap.tokenlessGranted === "boolean") {
      tokenlessGranted = snap.tokenlessGranted;
    }
    if (typeof snap.mediaHlsEnabled === "boolean") {
      mediaHlsEnabled = snap.mediaHlsEnabled;
    }
    lastStateVersion = snap.version || 0;
    lastServerSignalMs = Date.now();
    if (!clockSynced) {
      serverOffsetMs = snap.serverTimeMs - Date.now();
    }
    state = snap;
    if (el.toggleTokenless) {
      el.toggleTokenless.checked = tokenlessGranted;
    }
    if (prevTokenless !== tokenlessGranted) {
      updateHostVisibility();
      if (maybeRedirectOutOfControl()) return;
      if (maybeAutoRedirectToControl()) return;
    }
    renderUI();
    syncMediaPlayback(false);
  }

  function handlePermissionUpdate(data) {
    const nextCanControl = Boolean(data && data.canControl);
    if (data && typeof data.tokenlessGranted === "boolean") {
      tokenlessGranted = data.tokenlessGranted;
    }
    if (permissionsInitialized && !isHost && nextCanControl !== canControl) {
      showToast(nextCanControl
        ? "Хост выдал вам управление эфиром"
        : "Хост отозвал доступ к управлению");
    }
    canControl = nextCanControl;
    permissionsInitialized = true;
    updateHostVisibility();
    bindMediaSessionHandlers();
    updateMediaSessionMetadata();
    if (maybeRedirectOutOfControl()) return;
    if (maybeAutoRedirectToControl()) return;
    renderQueue();
  }

  let sseConnected = false;

  async function fetchState() {
    try {
      const res = await fetch(`/api/state?t=${Date.now()}`, { cache: "no-store" });
      if (res.ok) {
        const snap = await res.json();
        applySnapshot(snap);
      }
    } catch (_e) {}
  }

  function connectRealtime() {
    if (activeWS) {
      try { activeWS.close(); } catch (_e) {}
      activeWS = null;
      wsConnected = false;
    }
    if (activeEventSource) {
      activeEventSource.close();
      activeEventSource = null;
      sseConnected = false;
    }

    if (typeof WebSocket === "undefined") {
      connectSSE();
      return;
    }

    const params = new URLSearchParams();
    params.set("clientId", clientId);
    if (isControlRoute && isHost) {
      params.set("role", "host");
      if (queryToken) params.set("token", queryToken);
    } else if (viewerName) {
      params.set("name", viewerName);
    }

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${proto}//${window.location.host}/ws?${params.toString()}`;
    let opened = false;
    let ws;
    try {
      ws = new WebSocket(wsUrl);
    } catch (_e) {
      connectSSE();
      return;
    }
    activeWS = ws;

    ws.onopen = () => {
      opened = true;
      wsConnected = true;
      sseConnected = true;
      lastServerSignalMs = Date.now();
      el.connectionPill.hidden = true;
    };

    ws.onmessage = (ev) => {
      lastServerSignalMs = Date.now();
      el.connectionPill.hidden = true;
      try {
        const msg = JSON.parse(ev.data);
        if (!msg || !msg.type) return;
        if (msg.type === "state" && msg.data) {
          applySnapshot(msg.data);
        } else if (msg.type === "permissions" && msg.data) {
          handlePermissionUpdate(msg.data);
        } else if (msg.type === "viewers" && msg.data) {
          renderViewers(msg.data);
        } else if (msg.type === "ping" && msg.data && msg.data.serverTimeMs) {
          if (!clockSynced) {
            serverOffsetMs = msg.data.serverTimeMs - Date.now();
          }
        }
      } catch (_e) {}
    };

    ws.onerror = () => {
      wsConnected = false;
    };

    ws.onclose = () => {
      wsConnected = false;
      if (activeWS === ws) activeWS = null;
      if (!opened) {
        connectSSE();
      } else {
        sseConnected = false;
        el.connectionPill.hidden = false;
      }
    };
  }

  function connectSSE() {
    if (activeEventSource) {
      activeEventSource.close();
      activeEventSource = null;
    }

    const params = new URLSearchParams();
    params.set("clientId", clientId);
    if (isControlRoute && isHost) {
      params.set("role", "host");
      if (queryToken) params.set("token", queryToken);
    } else if (viewerName) {
      params.set("name", viewerName);
    }

    const es = new EventSource(`/api/events?${params.toString()}`);
    activeEventSource = es;

    es.addEventListener("open", () => {
      sseConnected = true;
      lastServerSignalMs = Date.now();
      el.connectionPill.hidden = true;
    });

    es.addEventListener("ping", (ev) => {
      sseConnected = true;
      lastServerSignalMs = Date.now();
      el.connectionPill.hidden = true;
      try {
        const data = JSON.parse(ev.data);
        if (data && data.serverTimeMs) {
          if (!clockSynced) {
            serverOffsetMs = data.serverTimeMs - Date.now();
          }
        }
      } catch (_e) {}
    });

    es.addEventListener("state", (ev) => {
      sseConnected = true;
      lastServerSignalMs = Date.now();
      el.connectionPill.hidden = true;
      try {
        const snap = JSON.parse(ev.data);
        applySnapshot(snap);
      } catch (_e) {}
    });

    es.addEventListener("permissions", (ev) => {
      lastServerSignalMs = Date.now();
      try {
        handlePermissionUpdate(JSON.parse(ev.data));
      } catch (_e) {}
    });

    es.addEventListener("viewers", (ev) => {
      lastServerSignalMs = Date.now();
      try {
        renderViewers(JSON.parse(ev.data));
      } catch (_e) {}
    });

    es.addEventListener("error", () => {
      sseConnected = false;
      el.connectionPill.hidden = false;
    });
  }

  function setupToolbarFallback() {
    const bar = el.hostToolbar;
    if (!bar || "focusGroup" in HTMLElement.prototype) return;
    const items = Array.from(bar.querySelectorAll("button"));
    if (!items.length) return;

    items.forEach((b, i) => { b.tabIndex = i === 0 ? 0 : -1; });
    bar.addEventListener("focusin", ({ target }) => {
      if (items.includes(target)) {
        items.forEach((b) => { b.tabIndex = b === target ? 0 : -1; });
      }
    });
    bar.addEventListener("keydown", (e) => {
      const idx = items.indexOf(document.activeElement);
      if (idx === -1) return;
      const rtl = getComputedStyle(bar).direction === "rtl";
      const step = e.key === "ArrowRight" ? (rtl ? -1 : 1)
        : e.key === "ArrowLeft" ? (rtl ? 1 : -1)
        : 0;
      if (step !== 0) {
        e.preventDefault();
        const next = (idx + step + items.length) % items.length;
        items[next].focus();
      } else if (e.key === "Home") {
        e.preventDefault();
        items[0].focus();
      } else if (e.key === "End") {
        e.preventDefault();
        items[items.length - 1].focus();
      }
    });
  }

  function drawVisualizer() {
    const canvas = el.visualizer;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const w = canvas.clientWidth;
    const h = canvas.clientHeight;
    if (w > 0 && h > 0) {
      if (canvas.width !== Math.floor(w * dpr) || canvas.height !== Math.floor(h * dpr)) {
        canvas.width = Math.floor(w * dpr);
        canvas.height = Math.floor(h * dpr);
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, w, h);

      const isPlaying = Boolean(state && state.playing);
      const bars = 48;
      const gap = 4;
      const barW = Math.max(2, (w - gap * (bars + 1)) / bars);
      const baseY = h * 0.86;
      const maxBarH = h * 0.42;

      let hasLiveFreq = false;
      if (analyser && analyserData && isPlaying) {
        analyser.getByteFrequencyData(analyserData);
        for (let i = 0; i < analyserData.length; i++) {
          if (analyserData[i] > 2) {
            hasLiveFreq = true;
            break;
          }
        }
      }

      if (isPlaying) visPhase += 0.06;

      for (let i = 0; i < bars; i++) {
        let energy = 0.05;
        if (hasLiveFreq) {
          const bin = Math.min(analyserData.length - 1, Math.floor((i / bars) * (analyserData.length * 0.85)));
          energy = analyserData[bin] / 255;
        } else if (isPlaying) {
          const wave = Math.sin(visPhase + i * 0.34) * 0.35 + Math.cos(visPhase * 0.7 - i * 0.19) * 0.25 + 0.45;
          const centerWeight = 1 - Math.abs((i / (bars - 1)) * 2 - 1) * 0.55;
          energy = Math.max(0.08, wave * centerWeight * 0.72);
        }

        const bh = Math.max(4, energy * maxBarH);
        const x = gap + i * (barW + gap);
        const y = baseY - bh;

        ctx.fillStyle = isPlaying
          ? `rgba(255, 59, 48, ${(0.18 + energy * 0.52).toFixed(2)})`
          : "rgba(155, 163, 176, 0.14)";
        ctx.beginPath();
        if (typeof ctx.roundRect === "function") {
          ctx.roundRect(x, y, barW, bh, 3);
        } else {
          ctx.rect(x, y, barW, bh);
        }
        ctx.fill();
      }
    }
    requestAnimationFrame(drawVisualizer);
  }

  function wireEvents() {
    el.btnJoinLive.addEventListener("click", () => {
      const active = activeMediaEl();
      if (state && state.mode !== "system-audio") {
        ensureAudioContext(active);
      }
      userUnlocked = true;
      el.joinOverlay.hidden = true;
      syncMediaPlayback(true);
      tryPlay(active);
    });

    el.btnLocalMute.addEventListener("click", () => {
      const next = el.btnLocalMute.getAttribute("aria-pressed") !== "true";
      el.btnLocalMute.setAttribute("aria-pressed", next ? "true" : "false");
      applyLocalVolume();
    });

    el.localVolume.addEventListener("input", () => {
      if (Number(el.localVolume.value) > 0 && el.btnLocalMute.getAttribute("aria-pressed") === "true") {
        el.btnLocalMute.setAttribute("aria-pressed", "false");
      }
      applyLocalVolume();
    });

    if (el.btnStageMenu && el.stageMenu) {
      el.btnStageMenu.addEventListener("click", (e) => {
        e.stopPropagation();
        setStageMenuOpen(el.stageMenu.hidden);
      });
      el.stageMenu.addEventListener("click", (e) => {
        e.stopPropagation();
      });
      document.addEventListener("click", () => {
        if (!el.stageMenu.hidden) {
          setStageMenuOpen(false);
        }
      });
      document.addEventListener("keydown", (e) => {
        if (e.key === "Escape" && !el.stageMenu.hidden) {
          setStageMenuOpen(false);
        }
      });
    }

    el.btnResync.addEventListener("click", async () => {
      setStageMenuOpen(false);
      await syncServerClock(5);
      await fetchState();
      syncMediaPlayback(true);
      showToast("Синхронизировано с эфиром");
    });

    el.livePill.addEventListener("click", async () => {
      await fetchState();
      syncMediaPlayback(true);
      showToast("Переход в прямой эфир");
    });

    el.btnTheater.addEventListener("click", () => {
      const active = el.layout.classList.toggle("theater");
      el.btnTheater.setAttribute("aria-pressed", active ? "true" : "false");
      el.btnTheater.setAttribute("aria-checked", active ? "true" : "false");
      if (el.theaterStateVal) {
        el.theaterStateVal.textContent = active ? "Вкл" : "Выкл";
      }
      setStageMenuOpen(false);
    });

    el.btnFullscreen.addEventListener("click", () => {
      if (document.fullscreenElement) {
        document.exitFullscreen().catch(() => {});
      } else if (el.stage.requestFullscreen) {
        el.stage.requestFullscreen().catch(() => {});
      } else if (el.video.webkitEnterFullscreen && !el.video.hidden) {
        el.video.webkitEnterFullscreen();
      }
    });

    function getShareURL() {
      const host = location.hostname;
      if (host === "localhost" || host === "127.0.0.1") {
        if (httpLanUrls.length > 0) {
          return httpLanUrls[0];
        }
        if (httpPort > 0) {
          return `http://${host}${httpPort === 80 ? "" : ":" + httpPort}/`;
        }
        return window.location.origin.replace(/^https:/i, "http:") + "/";
      }
      if (httpPort > 0) {
        return `http://${host}${httpPort === 80 ? "" : ":" + httpPort}/`;
      }
      if (httpLanUrls.length > 0) {
        return httpLanUrls[0];
      }
      return window.location.origin.replace(/^https:/i, "http:") + "/";
    }

    function openShareModal() {
      const shareUrl = getShareURL();
      if (!el.shareModal || !el.shareQrImg || !el.shareUrlInput) {
        showToast(`Адрес эфира: ${shareUrl}`);
        return;
      }
      el.shareUrlInput.value = shareUrl;
      el.shareQrImg.src = `/api/qr?text=${encodeURIComponent(shareUrl)}`;
      if (el.btnShareCopy) {
        el.btnShareCopy.textContent = "Копировать";
      }
      el.shareModal.hidden = false;
    }

    function closeShareModal() {
      if (el.shareModal) {
        el.shareModal.hidden = true;
      }
    }

    async function copyTextToClipboard(text) {
      if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
        try {
          await navigator.clipboard.writeText(text);
          return true;
        } catch (_e) {}
      }
      if (el.shareUrlInput) {
        try {
          el.shareUrlInput.focus();
          el.shareUrlInput.select();
          el.shareUrlInput.setSelectionRange(0, text.length);
          if (document.execCommand && document.execCommand("copy")) {
            return true;
          }
        } catch (_e) {}
      }
      return false;
    }

    el.btnCopyLink.addEventListener("click", () => {
      openShareModal();
    });

    if (el.btnShareClose) {
      el.btnShareClose.addEventListener("click", closeShareModal);
    }

    if (el.shareModal) {
      el.shareModal.addEventListener("click", (e) => {
        if (e.target === el.shareModal) {
          closeShareModal();
        }
      });
      document.addEventListener("keydown", (e) => {
        if (e.key === "Escape" && !el.shareModal.hidden) {
          closeShareModal();
        }
      });
    }

    if (el.shareUrlInput) {
      el.shareUrlInput.addEventListener("click", () => {
        el.shareUrlInput.select();
      });
    }

    if (el.btnShareCopy) {
      el.btnShareCopy.addEventListener("click", async () => {
        const shareUrl = el.shareUrlInput ? el.shareUrlInput.value : getShareURL();
        const ok = await copyTextToClipboard(shareUrl);
        if (ok) {
          el.btnShareCopy.textContent = "Скопировано ✓";
          showToast(`Ссылка скопирована: ${shareUrl}`);
          setTimeout(() => {
            if (el.btnShareCopy) el.btnShareCopy.textContent = "Копировать";
          }, 1800);
        } else {
          showToast(`Адрес эфира: ${shareUrl}`);
        }
      });
    }

    // Media element listeners
    [el.audio, el.video].forEach((m) => {
      m.addEventListener("play", () => {
        if (state && state.mode !== "system-audio") {
          ensureAudioContext(m);
        }
      });
      m.addEventListener("ended", () => {
        if (state && state.mode === "media" && state.currentTrack) {
          reportEnded(state.currentTrack.id);
          setTimeout(() => fetchState(), 180);
        }
      });
    });

    // Player bar transport controls (visible when user has control rights)
    el.playerPrev.addEventListener("click", () => {
      if (el.playerPrev.disabled) return;
      sendControl("prev");
    });
    if (el.playerPlayPause) {
      el.playerPlayPause.addEventListener("click", () => {
        if (state && state.playing) {
          sendControl("pause");
        } else {
          userUnlocked = true;
          el.joinOverlay.hidden = true;
          sendControl("play");
        }
      });
    }
    el.playerNext.addEventListener("click", () => {
      if (el.playerNext.disabled) return;
      sendControl("next");
    });

    // Host controls
    el.ctrlPlayPause.addEventListener("click", () => sendControl("toggle"));
    el.ctrlNext.addEventListener("click", () => {
      if (el.ctrlNext.getAttribute("aria-disabled") === "true") return;
      sendControl("next");
    });
    el.ctrlPrev.addEventListener("click", () => {
      if (el.ctrlPrev.getAttribute("aria-disabled") === "true") return;
      sendControl("prev");
    });
    el.ctrlBack10.addEventListener("click", () => {
      if (el.ctrlBack10.getAttribute("aria-disabled") === "true") return;
      sendControl("seek_by", { delta: -10 });
    });
    el.ctrlBack30.addEventListener("click", () => {
      if (el.ctrlBack30.getAttribute("aria-disabled") === "true") return;
      sendControl("seek_by", { delta: -30 });
    });
    el.ctrlFwd10.addEventListener("click", () => {
      if (el.ctrlFwd10.getAttribute("aria-disabled") === "true") return;
      sendControl("seek_by", { delta: 10 });
    });
    el.ctrlFwd30.addEventListener("click", () => {
      if (el.ctrlFwd30.getAttribute("aria-disabled") === "true") return;
      sendControl("seek_by", { delta: 30 });
    });
    el.ctrlShuffle.addEventListener("click", () => {
      if (el.ctrlShuffle.getAttribute("aria-disabled") === "true") return;
      sendControl("shuffle");
    });
    el.ctrlRepeat.addEventListener("click", () => {
      if (el.ctrlRepeat.getAttribute("aria-disabled") === "true") return;
      sendControl("repeat");
    });
    el.ctrlRestart.addEventListener("click", () => {
      if (el.ctrlRestart.getAttribute("aria-disabled") === "true") return;
      sendControl("restart");
    });
    el.rateSelect.addEventListener("change", () => {
      sendControl("rate", { rate: Number(el.rateSelect.value) });
    });

    el.qualitySelect.addEventListener("change", () => {
      // Контроллер, меняющий общее качество сервера, сбрасывает свой ручной оверрайд в "auto",
      // чтобы изменение сразу отобразилось и у него самого.
      manualQuality = "auto";
      try { localStorage.setItem("efireostreamer_local_quality", "auto"); } catch (_e) {}
      if (el.localQuality) {
        el.localQuality.value = "auto";
        updateAutoQualityLabel();
      }
      sendControl("quality", { quality: el.qualitySelect.value });
    });

    if (el.btnWebRTC) {
      el.btnWebRTC.addEventListener("click", () => {
        if (!webrtcEnabled || typeof RTCPeerConnection === "undefined") {
          showToast("WebRTC недоступен");
          return;
        }
        useWebRTC = !useWebRTC;
        try { localStorage.setItem("efireostreamer_webrtc", useWebRTC ? "1" : "0"); } catch (_e) {}
        updateWebRTCButton();
        if (useWebRTC) {
          startWebRTC();
        } else {
          stopWebRTC(true);
          showToast("Переключено на HTTP-поток");
        }
      });
    }

    if (el.btnPCMSync) {
      el.btnPCMSync.addEventListener("click", () => {
        wantPCMSync = !wantPCMSync;
        try { localStorage.setItem("efireostreamer_pcm_sync", wantPCMSync ? "1" : "0"); } catch (_e) {}
        updatePCMSyncUI();
        if (wantPCMSync) {
          syncMediaPlayback(true);
          showToast("Синхро-эфир (PCM) включён");
        } else {
          stopPCMSync(true);
          showToast("Синхро-эфир (PCM) выключен");
        }
        setStageMenuOpen(false);
      });
    }

    if (el.btnSubtitles) {
      el.btnSubtitles.addEventListener("click", () => {
        wantSubtitles = !wantSubtitles;
        try { localStorage.setItem("efireostreamer_subtitles", wantSubtitles ? "1" : "0"); } catch (_e) {}
        updateSubtitlesUI();
        showToast(wantSubtitles ? "Субтитры включены" : "Субтитры выключены");
        setStageMenuOpen(false);
      });
    }

    if (el.btnWakeLock) {
      el.btnWakeLock.addEventListener("click", async () => {
        wantWakeLock = !wantWakeLock;
        try { localStorage.setItem("efireostreamer_wakelock", wantWakeLock ? "1" : "0"); } catch (_e) {}
        if (wantWakeLock) {
          await requestWakeLock();
          showToast("Экран не будет гаснуть");
        } else {
          releaseWakeLock();
          showToast("Блокировка сна снята");
        }
        updateWakeLockUI();
        setStageMenuOpen(false);
      });
    }

    if (el.localQuality) {
      el.localQuality.addEventListener("change", () => {
        manualQuality = el.localQuality.value || "auto";
        try { localStorage.setItem("efireostreamer_local_quality", manualQuality); } catch (_e) {}
        renderUI();
        syncMediaPlayback(true);
        const selOpt = el.localQuality.options[el.localQuality.selectedIndex];
        const label = (selOpt && selOpt.textContent) ? selOpt.textContent : manualQuality;
        showToast(`Локальное качество: ${label}`);
      });
    }

    if (el.btnEqReset) {
      el.btnEqReset.addEventListener("click", () => {
        for (const band of EQ_BANDS) eqGains[band.key] = 0;
        saveEqGains();
        applyEqGains();
        buildEqUI();
        showToast("Эквалайзер сброшен");
      });
    }

    el.ctrlServerMute.addEventListener("click", () => {
      sendControl("mute");
    });

    el.hostVolume.addEventListener("input", () => {
      isDraggingHostVolume = true;
      const val = Number(el.hostVolume.value);
      syncSliderCSS(el.hostVolume);
      el.hostVolumeVal.textContent = `${val}%`;
      el.hostVolume.setAttribute("aria-valuetext", `${val}%`);
      if (!hostVolThrottleTimer) {
        hostVolThrottleTimer = setTimeout(() => {
          hostVolThrottleTimer = null;
          sendControl("volume", { volume: Number(el.hostVolume.value) });
        }, 120);
      }
    });
    el.hostVolume.addEventListener("change", () => {
      isDraggingHostVolume = false;
      clearTimeout(hostVolThrottleTimer);
      hostVolThrottleTimer = null;
      sendControl("volume", { volume: Number(el.hostVolume.value) });
    });

    el.hostSeek.addEventListener("input", () => {
      isScrubbing = true;
      syncSliderCSS(el.hostSeek);
      el.scrubCurrent.textContent = formatTime(Number(el.hostSeek.value));
    });
    el.hostSeek.addEventListener("change", () => {
      const target = Number(el.hostSeek.value);
      isScrubbing = false;
      sendControl("seek", { position: target });
    });

    el.queueSearch.addEventListener("input", () => {
      queueFilter = el.queueSearch.value;
      renderQueue();
    });

    el.btnRevokeAll.addEventListener("click", () => revokeAllViewers());

    if (el.toggleTokenless) {
      el.toggleTokenless.addEventListener("change", async () => {
        const desired = el.toggleTokenless.checked;
        try {
          const res = await fetch("/api/host/tokenless", {
            method: "POST",
            headers: authHeaders(),
            body: JSON.stringify({ enabled: desired }),
          });
          if (!res.ok) {
            el.toggleTokenless.checked = tokenlessGranted;
            showToast("Не удалось изменить режим без токена");
            return;
          }
          const data = await res.json();
          tokenlessGranted = Boolean(data.tokenlessGranted);
          el.toggleTokenless.checked = tokenlessGranted;
          showToast(tokenlessGranted
            ? "Допущенные зрители могут входить в /control без токена"
            : "Для входа в /control снова требуется токен");
        } catch (_e) {
          el.toggleTokenless.checked = tokenlessGranted;
          showToast("Ошибка связи с сервером");
        }
      });
    }

    el.btnViewerName.addEventListener("click", () => {
      el.viewerNameInput.value = viewerName;
      el.viewerNameForm.hidden = false;
      el.viewerNameInput.focus();
    });

    el.btnViewerNameCancel.addEventListener("click", () => {
      el.viewerNameForm.hidden = true;
    });

    el.viewerNameForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      const nextName = el.viewerNameInput.value.trim().slice(0, 32);
      viewerName = nextName;
      try { localStorage.setItem("efireostreamer_viewer_name", viewerName); } catch (_e) {}
      el.viewerNameForm.hidden = true;
      updateViewerNameButton();
      try {
        await fetch("/api/client/name", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Client-Id": clientId },
          body: JSON.stringify({ clientId, name: viewerName }),
        });
        showToast(viewerName ? `Имя сохранено: ${viewerName}` : "Имя очищено");
      } catch (_e) {}
    });

    el.hostAuthForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      el.hostAuthError.hidden = true;
      const token = el.hostTokenInput.value.trim();
      if (!token) return;
      try {
        const res = await fetch("/api/control/auth", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ token }),
        });
        if (!res.ok) {
          const data = await res.json().catch(() => ({}));
          el.hostAuthError.textContent = data.error || "Неверный токен";
          el.hostAuthError.hidden = false;
          return;
        }
        isHost = true;
        canControl = true;
        updateHostVisibility();
        renderUI();
        connectSSE();
        fetchHostViewers();
        showToast("Пульт управления разблокирован");
      } catch (_e) {
        el.hostAuthError.textContent = "Ошибка сети";
        el.hostAuthError.hidden = false;
      }
    });

    // Keyboard shortcuts for Host on /control or granted viewers on /
    document.addEventListener("keydown", (e) => {
      if (!hasActiveControls()) return;
      if (e.target && ["INPUT", "TEXTAREA", "SELECT"].includes(e.target.tagName)) return;
      if (e.metaKey || e.ctrlKey || e.altKey) return;

      switch (e.key) {
        case " ":
        case "k":
        case "K":
          e.preventDefault();
          sendControl("toggle");
          break;
        case "ArrowRight":
          if (!el.hostToolbar.contains(document.activeElement)) {
            e.preventDefault();
            sendControl("seek_by", { delta: 10 });
          }
          break;
        case "ArrowLeft":
          if (!el.hostToolbar.contains(document.activeElement)) {
            e.preventDefault();
            sendControl("seek_by", { delta: -10 });
          }
          break;
        case "n":
        case "N":
          e.preventDefault();
          sendControl("next");
          break;
        case "b":
        case "B":
          e.preventDefault();
          sendControl("prev");
          break;
        case "s":
        case "S":
          e.preventDefault();
          sendControl("shuffle");
          break;
        case "l":
        case "L":
          e.preventDefault();
          sendControl("repeat");
          break;
        case "0":
          e.preventDefault();
          sendControl("restart");
          break;
        case "m":
        case "M":
          e.preventDefault();
          sendControl("mute");
          break;
        case ",":
          e.preventDefault();
          sendControl("volume_by", { delta: -10 });
          break;
        case ".":
          e.preventDefault();
          sendControl("volume_by", { delta: 10 });
          break;
      }
    });
  }

  function updateViewerNameButton() {
    el.btnViewerName.textContent = viewerName ? `Вы: ${viewerName}` : "Представиться";
  }

  function updateHostVisibility() {
    if (el.toggleTokenless) {
      el.toggleTokenless.checked = tokenlessGranted;
    }
    if (isControlRoute) {
      const tokenlessViewer = !isHost && canControl && tokenlessGranted;
      if (tokenlessViewer) {
        wasUnlockedOnControl = true;
      }
      const unlocked = isHost || tokenlessViewer;
      el.roleBadge.textContent = tokenlessViewer ? "Управление без токена" : "Пульт хоста";
      el.roleBadge.hidden = false;
      el.navModeLink.hidden = false;
      el.navModeLink.href = "/?view=1";
      el.navModeLink.textContent = "Эфир";
      if (el.brandLink) el.brandLink.href = "/?view=1";
      el.hostControls.hidden = !unlocked;
      el.hostViewersCard.hidden = !isHost;
      el.hostAuthCard.hidden = unlocked;
      el.btnViewerName.hidden = isHost;
      if (isHost) {
        el.viewerNameForm.hidden = true;
      } else {
        updateViewerNameButton();
      }
      el.hostControlsHint.textContent = tokenlessViewer
        ? "Доступ без токена открыт хостом — изменения синхронизируются у всех"
        : "Изменения синхронизируются у всех зрителей";
      document.title = tokenlessViewer ? "EfireoStreamer — Пульт управления" : "EfireoStreamer — Пульт хоста";
    } else {
      el.hostAuthCard.hidden = true;
      el.hostViewersCard.hidden = true;
      if (el.brandLink) el.brandLink.href = isExplicitViewMode ? "/?view=1" : "/";
      if (canOpenControlStudio()) {
        el.navModeLink.hidden = false;
        el.navModeLink.href = "/control";
        el.navModeLink.textContent = "Пульт";
      } else {
        el.navModeLink.hidden = true;
      }
      if (isHost) {
        el.roleBadge.hidden = true;
        el.hostControls.hidden = true;
        el.btnViewerName.hidden = true;
      } else {
        el.btnViewerName.hidden = false;
        updateViewerNameButton();
        el.hostControls.hidden = !canControl;
        el.roleBadge.textContent = "Доступ выдан";
        el.roleBadge.hidden = !canControl;
        el.hostControlsHint.textContent = "Хост выдал вам доступ к управлению эфиром";
      }
      document.title = "EfireoStreamer — Прямой эфир";
    }
    el.playerTransport.hidden = !hasActiveControls();
    if (el.hostAddCard) {
      el.hostAddCard.hidden = !hasActiveControls();
    }
    if (el.uploadRow) {
      // На сервере (хосте) загрузка самому себе бессмысленна — показываем только допущенным зрителям.
      el.uploadRow.hidden = isHost || !hasActiveControls();
    }
    if (el.addPathForm) {
      el.addPathForm.hidden = !isHost;
    }
    renderRequests();
    bindMediaSessionHandlers();
  }

  function osCAInstallHint() {
    const ua = (navigator.userAgent || "").toLowerCase();
    if (ua.indexOf("android") >= 0) {
      return "Android: скачайте → Настройки → Безопасность → Установить сертификат → Сертификат ЦС (CA).";
    }
    if (ua.indexOf("iphone") >= 0 || ua.indexOf("ipad") >= 0 || ua.indexOf("ipod") >= 0) {
      return "iOS: скачайте → Настройки → Профиль загружен → Установить → Доверие сертификатам.";
    }
    if (ua.indexOf("windows") >= 0) {
      return "Windows: откройте файл → Установить сертификат → Доверенные корневые центры сертификации.";
    }
    if (ua.indexOf("mac") >= 0) {
      return "macOS: откройте файл → Связка ключей → Всегда доверять.";
    }
    return "Linux: добавьте efireostreamer-ca.crt в доверенные корневые сертификаты системы/браузера.";
  }

  function buildHTTPSUrl() {
    const host = window.location.hostname;
    const isDefault = httpsPort === 443;
    const origin = `https://${host}${isDefault ? "" : (":" + httpsPort)}`;
    return origin + window.location.pathname + window.location.search + window.location.hash;
  }

  async function probeHTTPS() {
    if (!httpsPort || httpsPort <= 0) return false;
    const host = window.location.hostname;
    const checkUrl = `https://${host}:${httpsPort}/api/tls-check?t=${Date.now()}`;
    const controller = typeof AbortController !== "undefined" ? new AbortController() : null;
    const timer = controller ? setTimeout(() => controller.abort(), 2500) : null;
    try {
      const opts = { mode: "cors", cache: "no-store" };
      if (controller) opts.signal = controller.signal;
      const res = await fetch(checkUrl, opts);
      if (timer) clearTimeout(timer);
      return Boolean(res && res.ok);
    } catch (_e) {
      if (timer) clearTimeout(timer);
      return false;
    }
  }

  async function checkAndOfferHTTPS() {
    if (window.location.protocol !== "http:" || !httpsPort || !caAvailable) {
      return false;
    }
    const ok = await probeHTTPS();
    if (ok) {
      window.location.replace(buildHTTPSUrl());
      return true;
    }
    let dismissed = false;
    try { dismissed = sessionStorage.getItem("efireostreamer_ca_dismissed") === "1"; } catch (_e) {}
    if (!dismissed && el.caBanner) {
      if (el.caBannerHint) {
        el.caBannerHint.textContent = osCAInstallHint();
      }
      el.caBanner.hidden = false;
    }
    return false;
  }

  function setupSwitchFallback() {
    if (!el.toggleTokenless) return;
    if (!("switch" in HTMLInputElement.prototype)) {
      el.toggleTokenless.classList.add("switch-fallback");
      el.toggleTokenless.setAttribute("role", "switch");
    }
  }

  async function init() {
    applyLocalVolume();
    syncSliderCSS(el.hostSeek);
    syncSliderCSS(el.hostVolume);
    setupToolbarFallback();
    setupSwitchFallback();
    buildEqUI();
    initSyncOffsetUI();
    wireEvents();

    if (el.btnRequestsClear) {
      el.btnRequestsClear.addEventListener("click", () => hostRequestAction("clear", 0));
    }
    if (el.addUrlForm) {
      el.addUrlForm.addEventListener("submit", (e) => {
        e.preventDefault();
        addRemoteMediaURL(false);
      });
    }
    if (el.btnAddUrlPlay) {
      el.btnAddUrlPlay.addEventListener("click", () => addRemoteMediaURL(true));
    }
    if (el.btnUploadFiles) {
      el.btnUploadFiles.addEventListener("click", () => uploadLocalMediaFiles());
    }
    if (el.addPathForm) {
      el.addPathForm.addEventListener("submit", (e) => {
        e.preventDefault();
        addServerLocalPath();
      });
    }
    if (el.btnOpenFS) {
      el.btnOpenFS.addEventListener("click", () => {
        fsSelectedPaths = {};
        updateFSSelectedButton();
        const cur = el.addPathInput ? el.addPathInput.value.trim() : "";
        openFSBrowser(cur);
      });
    }
    if (el.btnFSUp) {
      el.btnFSUp.addEventListener("click", () => {
        if (fsParentDir) openFSBrowser(fsParentDir);
      });
    }
    if (el.btnFSRoots) {
      el.btnFSRoots.addEventListener("click", () => openFSBrowser("__roots__"));
    }
    if (el.btnFSClose) {
      el.btnFSClose.addEventListener("click", () => closeFSBrowser());
    }
    if (el.fsModal) {
      el.fsModal.addEventListener("click", (e) => {
        if (e.target === el.fsModal) closeFSBrowser();
      });
    }
    if (el.btnFSPickDir) {
      el.btnFSPickDir.addEventListener("click", () => {
        if (fsCurrentDir && fsCurrentDir !== "__roots__" && el.addPathInput) {
          el.addPathInput.value = fsCurrentDir;
          closeFSBrowser();
        }
      });
    }
    if (el.btnFSAddSelected) {
      el.btnFSAddSelected.addEventListener("click", () => {
        const list = Object.keys(fsSelectedPaths);
        if (list.length === 0) return;
        addServerPaths(list, false).then(() => {
          fsSelectedPaths = {};
          updateFSSelectedButton();
          closeFSBrowser();
        });
      });
    }
    if (el.btnTryHTTPS) {
      el.btnTryHTTPS.addEventListener("click", async () => {
        const ok = await probeHTTPS();
        if (ok) {
          window.location.replace(buildHTTPSUrl());
        } else {
          showToast("Сначала установите efireostreamer-ca.crt в доверенные сертификаты");
        }
      });
    }
    if (el.btnDismissCA) {
      el.btnDismissCA.addEventListener("click", () => {
        if (el.caBanner) el.caBanner.hidden = true;
        try { sessionStorage.setItem("efireostreamer_ca_dismissed", "1"); } catch (_e) {}
      });
    }

    // PWA: регистрируем service worker (только на https или localhost — иначе браузер запретит)
    if ("serviceWorker" in navigator && (location.protocol === "https:" || location.hostname === "localhost" || location.hostname === "127.0.0.1")) {
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    }

    try {
      const notice = sessionStorage.getItem("efireostreamer_notice");
      if (notice) {
        sessionStorage.removeItem("efireostreamer_notice");
        showToast(notice);
      }
    } catch (_e) {}

    try {
      const whoParams = new URLSearchParams();
      whoParams.set("clientId", clientId);
      if (queryToken) whoParams.set("token", queryToken);
      const res = await fetch(`/api/whoami?${whoParams.toString()}`, {
        headers: { "X-Client-Id": clientId },
      });
      if (res.ok) {
        const info = await res.json();
        isHost = Boolean(info.isHost);
        canControl = Boolean(info.canControl);
        tokenlessGranted = Boolean(info.tokenlessGranted);
        permissionsInitialized = true;
        hasFFmpeg = Boolean(info.hasFFmpeg);
        webrtcEnabled = Boolean(info.webrtcEnabled);
        if (!webrtcEnabled || typeof RTCPeerConnection === "undefined") {
          useWebRTC = false;
        }
        updateWebRTCButton();
        mediaHlsEnabled = Boolean(info.mediaHlsEnabled);
        httpPort = Number(info.httpPort) || 0;
        httpLanUrls = Array.isArray(info.httpLanUrls) ? info.httpLanUrls : [];
        httpsPort = Number(info.httpsPort) || 0;
        caAvailable = Boolean(info.caAvailable);
        lanUrls = Array.isArray(info.lanUrls) ? info.lanUrls : [];
      }
    } catch (_e) {}

    if (await checkAndOfferHTTPS()) return;

    if (maybeAutoRedirectToControl()) return;

    updateHostVisibility();
    await syncServerClock(5);
    await fetchState();
    loadMyVotes();
    runSpeedAutoTest();
    if (isHost && isControlRoute) {
      fetchHostViewers();
    }
    connectRealtime();

    setInterval(runSyncPLL, 200);
    setInterval(() => { sampleServerClockOnce(); }, 8000);
    setInterval(updateClockDisplays, 500);
    setInterval(() => {
      const staleMs = Date.now() - lastServerSignalMs;
      if (!sseConnected || staleMs > 10000) {
        fetchState();
        if (isHost && isControlRoute) fetchHostViewers();
        if (staleMs > 12500) {
          connectRealtime();
        }
      }
      if (state && state.playing && state.mode === "media" && userUnlocked) {
        syncMediaPlayback(false);
      }
    }, 2500);

    const recoverConnection = () => {
      fetchState();
      if (isHost && isControlRoute) fetchHostViewers();
      if (!sseConnected || Date.now() - lastServerSignalMs > 8000) {
        connectRealtime();
      }
    };
    document.addEventListener("visibilitychange", () => {
      if (!document.hidden) {
        recoverConnection();
        if (wantWakeLock) requestWakeLock();
      }
    });
    updateWakeLockUI();
    if (wantWakeLock) requestWakeLock();
    window.addEventListener("focus", recoverConnection);
    window.addEventListener("online", recoverConnection);

    requestAnimationFrame(drawVisualizer);
  }

  init();
})();
