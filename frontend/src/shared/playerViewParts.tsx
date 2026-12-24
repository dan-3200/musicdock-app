import { type ReactNode } from "react";
import { Heart,ListPlus,Music2 } from "lucide-react";

import type { VideoResult } from "./track";
import emptyPlayerArtwork from "../assets/player-empty.png";

export function formatTime(seconds: number): string {
  if (!seconds || isNaN(seconds)) return "0:00";
  const minutes = Math.floor(seconds / 60);
  const remainder = Math.floor(seconds % 60);
  return `${minutes}:${remainder.toString().padStart(2, "0")}`;
}
export const viewMotion = { initial: { opacity: 0, y: 4 }, animate: { opacity: 1, y: 0 }, exit: { opacity: 0, y: -4 }, transition: { duration: 0.16 } };

export function relativeTime(timestamp: number) {
  const minutes = Math.max(0, Math.floor((Date.now() - timestamp) / 60_000));
  if (minutes < 1) return "agora";
  if (minutes < 60) return `${minutes} min`;
  const hours = Math.floor(minutes / 60);
  return hours < 24 ? `${hours} h` : new Intl.DateTimeFormat("pt-BR", { day: "2-digit", month: "short" }).format(timestamp);
}

export function IconButton({ label, children, active = false, onClick, disabled = false }: {
  label: string; children: ReactNode; active?: boolean; onClick: () => void; disabled?: boolean;
}) {
  return (
    <button type="button" aria-label={label} title={label} onClick={onClick} disabled={disabled}
      className={`dock-icon-button ${active ? "dock-icon-button--active" : ""}`}>
      {children}
    </button>
  );
}

export function SongArtwork({ song, playing, size = "large" }: { song: VideoResult | null; playing: boolean; size?: "large" | "small" }) {
  return (
    <div className={`artwork artwork--${size} ${playing ? "artwork--playing" : ""}`}>
      {song?.thumbnail ? <img src={song.thumbnail} alt={`Capa de ${song.title}`} /> : !song && size === "large" ? <img src={emptyPlayerArtwork} alt="" /> : <Music2 aria-hidden="true" />}
      <span className="artwork__glow" aria-hidden="true" />
    </div>
  );
}

export function SaveActions({ song, liked, onToggleLike, onAddToPlaylist }: {
  song: VideoResult;
  liked: boolean;
  onToggleLike: (song: VideoResult) => void;
  onAddToPlaylist: (song: VideoResult) => void;
}) {
  return (
    <div className="song-row__actions">
      <IconButton label={liked ? "Remover das músicas curtidas" : "Curtir música"} active={liked} onClick={() => onToggleLike(song)}>
        <Heart fill={liked ? "currentColor" : "none"} />
      </IconButton>
      <IconButton label="Adicionar à playlist" onClick={() => onAddToPlaylist(song)}><ListPlus /></IconButton>
    </div>
  );
}

