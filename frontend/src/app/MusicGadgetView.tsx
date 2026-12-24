import type { Dispatch, SetStateAction } from "react";
import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { AnimatePresence } from "framer-motion";
import { System } from "@wailsio/runtime";
import { Library, ListMusic, Minus, Music2, Search, Settings, Sparkles, X } from "lucide-react";

import type { DiscoveryPort } from "../features/discovery/discoveryPort";
import type { PlaybackPort } from "../features/playback/playbackPort";
import type { DesktopPort } from "../features/settings/desktopPort";
import type { StoragePort } from "../shared/storagePort";
import { useLibrary } from "../features/library/useLibrary";
import type { VideoResult } from "../shared/track";
import { usePlaybackHistory } from "../features/library/usePlaybackHistory";
import { useSearch, useSearchSuggestions } from "../features/discovery/useSearch";
import { usePlayer } from "../features/playback/usePlayer";
import { useRecommendations } from "../features/discovery/useRecommendations";
import { PlaylistPicker } from "../features/library/PlaylistPicker";

import { NowPlayingView } from "../features/playback/NowPlayingView";
import { DiscoveryView } from "../features/discovery/DiscoveryView";
import { QueueView } from "../features/playback/QueueView";
import { MusicLibraryView } from "../features/library/MusicLibraryView";
import { PlayerSettingsView } from "../features/settings/PlayerSettingsView";

type View = "now" | "search" | "library" | "queue" | "settings";
type ThemeMode = "light" | "dark";
type LibrarySection = "liked" | "playlists" | "history";
type DiscoverSection = "recommended" | "search";

export function MusicGadgetView({ discovery, playback, desktop, storage }: {
  discovery: DiscoveryPort;
  playback: PlaybackPort;
  desktop: DesktopPort;
  storage: StoragePort;
}) {
  const isAndroid = System.IsAndroid();
  const {
    queue, currentIndex, activeItem, hasNext, hasPrev, enqueue, enqueueAndPlay, dequeue,
    playAt, playNext, playPrev, volume, setVolume, currentTime, duration, isLoading,
    isDownloading, isPlaying, isPaused, error, play, pause, seek, download, autoplay, shuffle,
    loop, toggleAutoplay, toggleShuffle, cycleLoop,
  } = usePlayer(playback);
  const {
    results, isLoading: searchLoading, error: searchError, hasSearched,
    search, retry: retrySearch,
  } = useSearch(discovery);
  const { history, record: recordHistory, clear: clearHistory } = usePlaybackHistory(storage);
  const {
    likedSongs, playlists, isLiked, toggleLike, clearLikedSongs, createPlaylist,
    renamePlaylist, deletePlaylist, addSongToPlaylist, removeSongFromPlaylist,
    isSongInPlaylist,
  } = useLibrary(storage);
  const [view, setView] = useState<View>("now");
  const [librarySection, setLibrarySection] = useState<LibrarySection>("liked");
  const [discoverSection, setDiscoverSection] = useState<DiscoverSection>("recommended");
  const {
    recommendations, isLoading: recommendationsLoading, error: recommendationsError,
    hasSignals: hasRecommendationSignals, refresh: refreshRecommendations,
  } = useRecommendations(discovery, {
    enabled: view === "search" && discoverSection === "recommended", likedSongs, history,
  });
  const [selectedPlaylistId, setSelectedPlaylistId] = useState<string | null>(null);
  const [playlistTarget, setPlaylistTarget] = useState<VideoResult | null>(null);
  const [newPlaylistName, setNewPlaylistName] = useState("");
  const [theme, setTheme] = useState<ThemeMode>(() => storage.getItem("musicdock.theme") === "light" ? "light" : "dark");
  const [trayIconEnabled, setTrayIconEnabled] = useState(true);
  const [settingsError, setSettingsError] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [showSuggestions, setShowSuggestions] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);
  const suggestions = useSearchSuggestions(discovery, query);
  const queueIds = useMemo(() => new Set(queue.map((song) => song.id)), [queue]);
  const selectedPlaylist = useMemo(
    () => playlists.find((playlist) => playlist.id === selectedPlaylistId) ?? null,
    [playlists, selectedPlaylistId],
  );
  const lastVolume = useRef(volume || 25);

  useEffect(() => { if (volume > 0) lastVolume.current = volume; }, [volume]);
  useEffect(() => { if (activeItem) recordHistory(activeItem); }, [activeItem, recordHistory]);
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    storage.setItem("musicdock.theme", theme);
    if (isAndroid) desktop.SetSystemBarAppearance?.(theme);
  }, [theme, storage, desktop, isAndroid]);
  useEffect(() => {
    if (isAndroid) return;
    desktop.GetTrayIconEnabled()
      .then(setTrayIconEnabled)
      .catch(() => setSettingsError("Não foi possível ler a configuração da bandeja."));
  }, [desktop, isAndroid]);
  useEffect(() => {
    if (selectedPlaylistId && !selectedPlaylist) setSelectedPlaylistId(null);
  }, [selectedPlaylist, selectedPlaylistId]);

  const toggleMute = () => setVolume(volume === 0 ? lastVolume.current : 0);
  const toggleTrayIcon = async () => {
    const nextEnabled = !trayIconEnabled;
    setSettingsError(null);
    try {
      await desktop.SetTrayIconEnabled(nextEnabled);
      setTrayIconEnabled(nextEnabled);
    } catch {
      setSettingsError("Não foi possível salvar a configuração da bandeja.");
    }
  };
  const submitSearch = (value = query) => {
    const clean = value.trim();
    if (!clean) return;
    setQuery(clean);
    setDiscoverSection("search");
    setShowSuggestions(false);
    inputRef.current?.blur();
    void search(clean);
  };
  const submitNewPlaylist = (event: FormEvent) => {
    event.preventDefault();
    const playlist = createPlaylist(newPlaylistName);
    if (!playlist) return;
    setNewPlaylistName("");
    setSelectedPlaylistId(playlist.id);
  };
  const createPlaylistAndAdd = (name: string, song: VideoResult) => {
    const playlist = createPlaylist(name);
    if (!playlist) return false;
    addSongToPlaylist(playlist.id, song);
    return true;
  };
  const requestPlaylistRename = () => {
    if (!selectedPlaylist) return;
    const nextName = window.prompt("Novo nome da playlist", selectedPlaylist.name);
    if (nextName?.trim()) renamePlaylist(selectedPlaylist.id, nextName);
  };
  const requestPlaylistDelete = () => {
    if (!selectedPlaylist || !window.confirm(`Excluir a playlist “${selectedPlaylist.name}”?`)) return;
    deletePlaylist(selectedPlaylist.id);
    setSelectedPlaylistId(null);
  };
  const handleSeek = (event: React.ChangeEvent<HTMLInputElement>) => seek(Number(event.target.value));
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement;
      if (["INPUT", "BUTTON", "SELECT", "TEXTAREA"].includes(target?.tagName) || target?.isContentEditable || !activeItem) return;
      if (event.code === "Space") {
        event.preventDefault();
        if (isPaused) void play();
        else pause();
      }
      if (event.key === "ArrowRight") seek(Math.min(duration, currentTime + 5));
      if (event.key === "ArrowLeft") seek(Math.max(0, currentTime - 5));
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [activeItem, currentTime, duration, isPaused, pause, play, seek]);

  return (
    <main className="dock-shell">
      <section className="dock-window" aria-label="MusicDock" data-platform={isAndroid ? "android" : "desktop"}>
        <header className="dock-titlebar wails-draggable">
          <button type="button" className="dock-wordmark" onClick={() => setView("now")}>
            <span className="dock-wordmark__mark"><span /></span>
            <span>musicdock</span>
          </button>
          {!isAndroid && <div className="dock-window-actions">
            <button type="button" aria-label="Minimizar" onClick={desktop.Minimizar}><Minus /></button>
            <button type="button" aria-label={trayIconEnabled ? "Ocultar" : "Fechar"} onClick={trayIconEnabled ? desktop.WindowHide : desktop.CloseWindow}><X /></button>
          </div>}
        </header>

        <div className="dock-content">
          {view === "now" && (
            <button type="button" className="quick-search" onClick={() => {
              setDiscoverSection("search");
              setView("search");
              window.setTimeout(() => inputRef.current?.focus(), 250);
            }}>
              <Search aria-hidden="true" />
              <span>Buscar artista ou música</span>
            </button>
          )}
          <AnimatePresence mode="wait" initial={false}>
          {view === "now" && (
            <NowPlayingView
              key="now" activeItem={activeItem}
              isPlaying={isPlaying} error={error}
              currentTime={currentTime} duration={duration}
              handleSeek={handleSeek} shuffle={shuffle}
              toggleShuffle={toggleShuffle} playPrev={playPrev}
              hasPrev={hasPrev} isPaused={isPaused}
              play={play} pause={pause}
              isLoading={isLoading} playNext={playNext}
              hasNext={hasNext} loop={loop}
              cycleLoop={cycleLoop} autoplay={autoplay}
              toggleAutoplay={toggleAutoplay} toggleMute={toggleMute}
              volume={volume} setVolume={setVolume}
              isLiked={isLiked} toggleLike={toggleLike}
              setPlaylistTarget={setPlaylistTarget} download={download}
              isDownloading={isDownloading}
              canDownload={!isAndroid}
            />
          )}

          {view === "search" && (
            <DiscoveryView
              key="search" discoverSection={discoverSection}
              hasRecommendationSignals={hasRecommendationSignals} refreshRecommendations={refreshRecommendations}
              recommendationsLoading={recommendationsLoading} setDiscoverSection={setDiscoverSection}
              submitSearch={submitSearch} inputRef={inputRef}
              query={query} setShowSuggestions={setShowSuggestions}
              setQuery={setQuery} showSuggestions={showSuggestions}
              suggestions={suggestions} searchLoading={searchLoading}
              searchError={searchError} retrySearch={retrySearch}
              hasSearched={hasSearched} results={results}
              queueIds={queueIds} activeItem={activeItem}
              isPlaying={isPlaying} enqueueAndPlay={enqueueAndPlay}
              isLiked={isLiked} toggleLike={toggleLike}
              setPlaylistTarget={setPlaylistTarget} enqueue={enqueue}
              recommendations={recommendations} recommendationsError={recommendationsError}
            />
          )}

          {view === "queue" && (
            <QueueView key="queue" queue={queue} currentIndex={currentIndex} isPlaying={isPlaying} playAt={playAt} dequeue={dequeue} />
          )}
          {view === "library" && (
            <MusicLibraryView
              key="library" librarySection={librarySection}
              likedSongs={likedSongs} playlists={playlists}
              history={history} clearLikedSongs={clearLikedSongs}
              clearHistory={clearHistory} setLibrarySection={setLibrarySection}
              setSelectedPlaylistId={setSelectedPlaylistId} activeItem={activeItem}
              isPlaying={isPlaying} enqueueAndPlay={enqueueAndPlay}
              toggleLike={toggleLike} setPlaylistTarget={setPlaylistTarget}
              selectedPlaylist={selectedPlaylist} submitNewPlaylist={submitNewPlaylist}
              newPlaylistName={newPlaylistName} setNewPlaylistName={setNewPlaylistName}
              requestPlaylistRename={requestPlaylistRename} requestPlaylistDelete={requestPlaylistDelete}
              isLiked={isLiked} removeSongFromPlaylist={removeSongFromPlaylist}
            />
          )}
          {view === "settings" && (
            <PlayerSettingsView key="settings" theme={theme} setTheme={setTheme} trayIconEnabled={trayIconEnabled} toggleTrayIcon={toggleTrayIcon} settingsError={settingsError} showTraySettings={!isAndroid} />
          )}
          </AnimatePresence>
        </div>

      <PlayerNavigation view={view} setView={setView} likedSongs={likedSongs} queue={queue} />
        {playlistTarget && (
          <PlaylistPicker
            song={playlistTarget}
            playlists={playlists}
            isSongInPlaylist={isSongInPlaylist}
            onAdd={addSongToPlaylist}
            onCreateAndAdd={createPlaylistAndAdd}
            onClose={() => setPlaylistTarget(null)}
          />
        )}
      </section>
    </main>
  );
}

export default MusicGadgetView;

function PlayerNavigation({ view, setView, likedSongs, queue }: {
  view: View;
  setView: Dispatch<SetStateAction<View>>;
  likedSongs: VideoResult[];
  queue: VideoResult[];
}) {
  return (
    <nav className="dock-nav" aria-label="Navegação principal">
          <button type="button" aria-current={view === "now" ? "page" : undefined} className={view === "now" ? "is-active" : ""} onClick={() => setView("now")}><Music2 /><span>Agora</span></button>
          <button type="button" aria-current={view === "search" ? "page" : undefined} className={view === "search" ? "is-active" : ""} onClick={() => setView("search")}><Sparkles /><span>Descobrir</span></button>
          <button type="button" aria-current={view === "library" ? "page" : undefined} className={view === "library" ? "is-active" : ""} onClick={() => setView("library")}><Library /><span>Biblioteca</span>{likedSongs.length > 0 && <b>{likedSongs.length}</b>}</button>
          <button type="button" aria-current={view === "queue" ? "page" : undefined} className={view === "queue" ? "is-active" : ""} onClick={() => setView("queue")}><ListMusic /><span>Fila</span>{queue.length > 0 && <b>{queue.length}</b>}</button>
          <button type="button" aria-current={view === "settings" ? "page" : undefined} className={view === "settings" ? "is-active" : ""} onClick={() => setView("settings")}><Settings /><span>Config</span></button>
        </nav>
  );
}
