import type { ChangeEvent, Dispatch, SetStateAction } from "react";
import { type CSSProperties } from "react";
import { motion } from "framer-motion";
import { Download, Heart, ListPlus, Loader2, Pause, Play, Repeat, Repeat1, Shuffle, SkipBack, SkipForward, Volume2, VolumeX } from "lucide-react";

import type { VideoResult } from "../../shared/track";

import { formatTime, viewMotion, IconButton, SongArtwork } from "../../shared/playerViewParts";
import type { LoopMode } from "./usePlayer";

export function NowPlayingView({ activeItem, isPlaying, error, currentTime, duration, handleSeek, shuffle, toggleShuffle, playPrev, hasPrev, isPaused, play, pause, isLoading, playNext, hasNext, loop, cycleLoop, autoplay, toggleAutoplay, toggleMute, volume, setVolume, isLiked, toggleLike, setPlaylistTarget, download, isDownloading, canDownload = true }: {
  activeItem: VideoResult | null;
  isPlaying: boolean;
  error: string | null;
  currentTime: number;
  duration: number;
  handleSeek: (event: ChangeEvent<HTMLInputElement, Element>) => void;
  shuffle: boolean;
  toggleShuffle: () => void;
  playPrev: () => void;
  hasPrev: boolean;
  isPaused: boolean;
  play: () => Promise<void>;
  pause: () => void;
  isLoading: boolean;
  playNext: () => void;
  hasNext: boolean;
  loop: LoopMode;
  cycleLoop: () => void;
  autoplay: boolean;
  toggleAutoplay: () => void;
  toggleMute: () => void;
  volume: number;
  setVolume: Dispatch<SetStateAction<number>>;
  isLiked: (songOrId: string | VideoResult) => boolean;
  toggleLike: (song: VideoResult) => void;
  setPlaylistTarget: Dispatch<SetStateAction<VideoResult | null>>;
  download: () => Promise<void>;
  isDownloading: boolean;
  canDownload?: boolean;
}) {
  return (
    <motion.div key="now" className="view-motion now-playing" {...viewMotion}>
      <div className="now-playing__art">
        <SongArtwork song={activeItem} playing={isPlaying} />
      </div>
      <div className="now-playing__panel">
        <div className="now-playing__meta">
          <h1>{activeItem?.title ?? "Sua próxima música começa aqui"}</h1>
          <p className="now-playing__hint">{activeItem ? "YouTube · streaming" : "Busque uma faixa e adicione à fila."}</p>
        </div>

      {error && <p className="player-error" role="alert">{error}</p>}

      <div className="progress-block">
        <div className="time-row"><span>{formatTime(currentTime)}</span><span>{formatTime(duration)}</span></div>
        <input
          aria-label="Progresso da música"
          aria-valuetext={`${formatTime(currentTime)} de ${formatTime(duration)}`}
          className="dock-range dock-range--progress"
          type="range"
          min="0"
          max={duration || 1}
          step="0.1"
          value={Math.min(currentTime, duration || 0)}
          disabled={!activeItem || duration <= 0}
          onChange={handleSeek}
          style={{ "--progress": `${duration ? (currentTime / duration) * 100 : 0}%` } as CSSProperties & { "--progress": string }}
        />
      </div>

      <PlaybackControls
        activeItem={activeItem} shuffle={shuffle}
        toggleShuffle={toggleShuffle} playPrev={playPrev}
        hasPrev={hasPrev} isPaused={isPaused}
        play={play} pause={pause}
        isLoading={isLoading} playNext={playNext}
        hasNext={hasNext} loop={loop}
        cycleLoop={cycleLoop}
      />
      <TrackActions
        activeItem={activeItem} autoplay={autoplay}
        toggleAutoplay={toggleAutoplay} toggleMute={toggleMute}
        volume={volume} setVolume={setVolume}
        isLiked={isLiked} toggleLike={toggleLike}
        setPlaylistTarget={setPlaylistTarget} download={download}
        isDownloading={isDownloading} canDownload={canDownload}
      />
      </div>
    </motion.div>
  );
}

function PlaybackControls({ activeItem, shuffle, toggleShuffle, playPrev, hasPrev, isPaused, play, pause, isLoading, playNext, hasNext, loop, cycleLoop }: {
  activeItem: VideoResult | null;
  shuffle: boolean;
  toggleShuffle: () => void;
  playPrev: () => void;
  hasPrev: boolean;
  isPaused: boolean;
  play: () => Promise<void>;
  pause: () => void;
  isLoading: boolean;
  playNext: () => void;
  hasNext: boolean;
  loop: LoopMode;
  cycleLoop: () => void;
}) {
  return (
    <div className="transport" aria-label="Controles de reprodução">
        <IconButton label="Embaralhar" active={shuffle} onClick={toggleShuffle}><Shuffle /></IconButton>
        <IconButton label="Faixa anterior" onClick={playPrev} disabled={!hasPrev}><SkipBack fill="currentColor" /></IconButton>
        <button type="button" className="play-button" aria-label={isPaused ? "Tocar" : "Pausar"} onClick={isPaused ? play : pause} disabled={!activeItem || isLoading}>
          {isLoading ? <Loader2 className="animate-spin" /> : isPaused ? <Play fill="currentColor" /> : <Pause fill="currentColor" />}
        </button>
        <IconButton label="Próxima faixa" onClick={playNext} disabled={!hasNext}><SkipForward fill="currentColor" /></IconButton>
        <IconButton label={loop === "one" ? "Repetir faixa" : "Repetir fila"} active={loop !== "off"} onClick={cycleLoop}>{loop === "one" ? <Repeat1 /> : <Repeat />}</IconButton>
      </div>
  );
}

function TrackActions({ activeItem, autoplay, toggleAutoplay, toggleMute, volume, setVolume, isLiked, toggleLike, setPlaylistTarget, download, isDownloading, canDownload }: {
  activeItem: VideoResult | null;
  autoplay: boolean;
  toggleAutoplay: () => void;
  toggleMute: () => void;
  volume: number;
  setVolume: Dispatch<SetStateAction<number>>;
  isLiked: (songOrId: string | VideoResult) => boolean;
  toggleLike: (song: VideoResult) => void;
  setPlaylistTarget: Dispatch<SetStateAction<VideoResult | null>>;
  download: () => Promise<void>;
  isDownloading: boolean;
  canDownload: boolean;
}) {
  return (
    <div className="now-playing__footer">
        <button type="button" className={`autoplay-toggle ${autoplay ? "is-on" : ""}`} onClick={toggleAutoplay}><span />Autoplay</button>
        <div className="volume-control">
          <button type="button" aria-label="Alternar mudo" onClick={toggleMute}>{volume === 0 ? <VolumeX /> : <Volume2 />}</button>
          <input aria-label="Volume" className="dock-range" type="range" min="0" max="100" value={volume} onChange={(event) => setVolume(Number(event.target.value))} />
        </div>
        <IconButton label={activeItem && isLiked(activeItem) ? "Remover das músicas curtidas" : "Curtir música"} active={!!activeItem && isLiked(activeItem)} onClick={() => activeItem && toggleLike(activeItem)} disabled={!activeItem}>
          <Heart fill={activeItem && isLiked(activeItem) ? "currentColor" : "none"} />
        </IconButton>
        <IconButton label="Adicionar à playlist" onClick={() => activeItem && setPlaylistTarget(activeItem)} disabled={!activeItem}><ListPlus /></IconButton>
        <IconButton label={canDownload ? "Baixar faixa" : "Download indisponível no Android"} onClick={download} disabled={!canDownload || !activeItem || isDownloading}>{isDownloading ? <Loader2 className="animate-spin" /> : <Download />}</IconButton>
      </div>
  );
}
