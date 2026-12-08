import type { Dispatch, SetStateAction } from "react";
import { type FormEvent } from "react";
import { motion } from "framer-motion";
import {
ChevronLeft,Clock3,Heart,ListMusic,ListPlus,Pencil,Plus,Trash2,X
} from "lucide-react";

import type { VideoResult } from "../../shared/track";

import { viewMotion, relativeTime, IconButton, SongArtwork, SaveActions } from "../../shared/playerViewParts";
import type { Playlist } from "./useLibrary";
import type { HistoryEntry } from "./usePlaybackHistory";

type LibrarySection = "liked" | "playlists" | "history";

export function MusicLibraryView({ librarySection, likedSongs, playlists, history, clearLikedSongs, clearHistory, setLibrarySection, setSelectedPlaylistId, activeItem, isPlaying, enqueueAndPlay, toggleLike, setPlaylistTarget, selectedPlaylist, submitNewPlaylist, newPlaylistName, setNewPlaylistName, requestPlaylistRename, requestPlaylistDelete, isLiked, removeSongFromPlaylist }: {
  librarySection: LibrarySection;
  likedSongs: VideoResult[];
  playlists: Playlist[];
  history: HistoryEntry[];
  clearLikedSongs: () => void;
  clearHistory: () => void;
  setLibrarySection: Dispatch<SetStateAction<LibrarySection>>;
  setSelectedPlaylistId: Dispatch<SetStateAction<string | null>>;
  activeItem: VideoResult | null;
  isPlaying: boolean;
  enqueueAndPlay: (video: VideoResult) => void;
  toggleLike: (song: VideoResult) => void;
  setPlaylistTarget: Dispatch<SetStateAction<VideoResult | null>>;
  selectedPlaylist: Playlist | null;
  submitNewPlaylist: (event: FormEvent<Element>) => void;
  newPlaylistName: string;
  setNewPlaylistName: Dispatch<SetStateAction<string>>;
  requestPlaylistRename: () => void;
  requestPlaylistDelete: () => void;
  isLiked: (songOrId: string | VideoResult) => boolean;
  removeSongFromPlaylist: (playlistId: string, songOrId: string | VideoResult) => void;
}) {
  return (
    <motion.div key="library" className="view-motion library-view" {...viewMotion}>
      <LibraryHeading librarySection={librarySection} likedSongs={likedSongs} playlists={playlists} history={history} clearLikedSongs={clearLikedSongs} clearHistory={clearHistory} />
      <div className="section-tabs section-tabs--library" role="tablist" aria-label="Seções da biblioteca">
        <button type="button" role="tab" aria-selected={librarySection === "liked"} className={librarySection === "liked" ? "is-active" : ""} onClick={() => { setLibrarySection("liked"); setSelectedPlaylistId(null); }}><Heart /> Curtidas</button>
        <button type="button" role="tab" aria-selected={librarySection === "playlists"} className={librarySection === "playlists" ? "is-active" : ""} onClick={() => setLibrarySection("playlists")}><ListMusic /> Playlists</button>
        <button type="button" role="tab" aria-selected={librarySection === "history"} className={librarySection === "history" ? "is-active" : ""} onClick={() => { setLibrarySection("history"); setSelectedPlaylistId(null); }}><Clock3 /> Histórico</button>
      </div>

      {librarySection === "liked" && (
        <div className="result-list">
          {likedSongs.length === 0 ? <div className="empty-state"><Heart /><strong>Nenhuma música curtida</strong><p>Use o coração no player ou nos resultados para guardar suas favoritas.</p></div> : likedSongs.map((song) => <motion.article layout className="song-row" key={song.id} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
            <SongArtwork song={song} playing={activeItem?.id === song.id && isPlaying} size="small" />
            <button type="button" className="song-row__main" onClick={() => enqueueAndPlay(song)}><strong>{song.title}</strong><span>Salva neste dispositivo</span></button>
            <SaveActions song={song} liked onToggleLike={toggleLike} onAddToPlaylist={setPlaylistTarget} />
          </motion.article>)}
        </div>
      )}

      <PlaylistSection
        librarySection={librarySection} playlists={playlists}
        setSelectedPlaylistId={setSelectedPlaylistId} activeItem={activeItem}
        isPlaying={isPlaying} enqueueAndPlay={enqueueAndPlay}
        toggleLike={toggleLike} selectedPlaylist={selectedPlaylist}
        submitNewPlaylist={submitNewPlaylist} newPlaylistName={newPlaylistName}
        setNewPlaylistName={setNewPlaylistName} requestPlaylistRename={requestPlaylistRename}
        requestPlaylistDelete={requestPlaylistDelete} isLiked={isLiked}
        removeSongFromPlaylist={removeSongFromPlaylist}
      />
      {librarySection === "history" && (
        <div className="result-list">
          {history.length === 0 ? <div className="empty-state"><Clock3 /><strong>O histórico está vazio</strong><p>As faixas reproduzidas aparecerão aqui.</p></div> : history.map((song) => <motion.article layout className="song-row" key={`${song.id}-${song.playedAt}`} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
            <SongArtwork song={song} playing={activeItem?.id === song.id && isPlaying} size="small" />
            <button type="button" className="song-row__main" onClick={() => enqueueAndPlay(song)}><strong>{song.title}</strong><span>Ouvida {relativeTime(song.playedAt)}</span></button>
            <SaveActions song={song} liked={isLiked(song)} onToggleLike={toggleLike} onAddToPlaylist={setPlaylistTarget} />
          </motion.article>)}
        </div>
      )}
    </motion.div>
  );
}

function LibraryHeading({ librarySection, likedSongs, playlists, history, clearLikedSongs, clearHistory }: {
  librarySection: LibrarySection;
  likedSongs: VideoResult[];
  playlists: Playlist[];
  history: HistoryEntry[];
  clearLikedSongs: () => void;
  clearHistory: () => void;
}) {
  return (
    <div className="view-heading view-heading--with-action">
        <div>
          <p className="eyebrow">SUA BIBLIOTECA</p>
          <h2>{librarySection === "liked" ? "Músicas curtidas" : librarySection === "playlists" ? "Playlists" : "Histórico"}</h2>
          <span>{librarySection === "liked" ? `${likedSongs.length} ${likedSongs.length === 1 ? "música" : "músicas"}` : librarySection === "playlists" ? `${playlists.length} ${playlists.length === 1 ? "playlist" : "playlists"}` : `${history.length} ${history.length === 1 ? "faixa" : "faixas"}`}</span>
        </div>
        {librarySection === "liked" && likedSongs.length > 0 && <button type="button" className="text-action" onClick={clearLikedSongs}>Limpar</button>}
        {librarySection === "history" && history.length > 0 && <button type="button" className="text-action" onClick={clearHistory}>Limpar</button>}
      </div>
  );
}

function PlaylistSection({ librarySection, playlists, setSelectedPlaylistId, activeItem, isPlaying, enqueueAndPlay, toggleLike, selectedPlaylist, submitNewPlaylist, newPlaylistName, setNewPlaylistName, requestPlaylistRename, requestPlaylistDelete, isLiked, removeSongFromPlaylist }: {
  librarySection: LibrarySection;
  playlists: Playlist[];
  setSelectedPlaylistId: Dispatch<SetStateAction<string | null>>;
  activeItem: VideoResult | null;
  isPlaying: boolean;
  enqueueAndPlay: (video: VideoResult) => void;
  toggleLike: (song: VideoResult) => void;
  selectedPlaylist: Playlist | null;
  submitNewPlaylist: (event: FormEvent<Element>) => void;
  newPlaylistName: string;
  setNewPlaylistName: Dispatch<SetStateAction<string>>;
  requestPlaylistRename: () => void;
  requestPlaylistDelete: () => void;
  isLiked: (songOrId: string | VideoResult) => boolean;
  removeSongFromPlaylist: (playlistId: string, songOrId: string | VideoResult) => void;
}) {
  return (
    <>
{librarySection === "playlists" && !selectedPlaylist && <>
        <form className="playlist-create" onSubmit={submitNewPlaylist}>
          <input value={newPlaylistName} maxLength={100} onChange={(event) => setNewPlaylistName(event.target.value)} placeholder="Nome da nova playlist" aria-label="Nome da nova playlist" />
          <button type="submit" disabled={!newPlaylistName.trim()}><Plus /> Criar</button>
        </form>
        <div className="playlist-grid">
          {playlists.length === 0 ? <div className="empty-state"><ListMusic /><strong>Crie sua primeira playlist</strong><p>Agrupe músicas para ouvir quando quiser.</p></div> : playlists.map((playlist) => (
            <button type="button" className="playlist-card" key={playlist.id} onClick={() => setSelectedPlaylistId(playlist.id)}>
              <span className="playlist-card__cover"><ListMusic /></span>
              <span><strong>{playlist.name}</strong><small>{playlist.songs.length} {playlist.songs.length === 1 ? "faixa" : "faixas"}</small></span>
            </button>
          ))}
        </div>
      </>}

      {librarySection === "playlists" && selectedPlaylist && <>
        <div className="playlist-detail">
          <button type="button" className="playlist-detail__back" aria-label="Voltar para playlists" onClick={() => setSelectedPlaylistId(null)}><ChevronLeft /></button>
          <div><strong>{selectedPlaylist.name}</strong><span>{selectedPlaylist.songs.length} {selectedPlaylist.songs.length === 1 ? "faixa" : "faixas"}</span></div>
          <IconButton label="Renomear playlist" onClick={requestPlaylistRename}><Pencil /></IconButton>
          <IconButton label="Excluir playlist" onClick={requestPlaylistDelete}><Trash2 /></IconButton>
        </div>
        <div className="result-list result-list--flush">
          {selectedPlaylist.songs.length === 0 ? <div className="empty-state"><ListPlus /><strong>Playlist vazia</strong><p>Adicione músicas usando o botão de playlist.</p></div> : selectedPlaylist.songs.map((song) => <motion.article layout className="song-row" key={song.id} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
            <SongArtwork song={song} playing={activeItem?.id === song.id && isPlaying} size="small" />
            <button type="button" className="song-row__main" onClick={() => enqueueAndPlay(song)}><strong>{song.title}</strong><span>Na playlist {selectedPlaylist.name}</span></button>
            <IconButton label={isLiked(song) ? "Remover das músicas curtidas" : "Curtir música"} active={isLiked(song)} onClick={() => toggleLike(song)}><Heart fill={isLiked(song) ? "currentColor" : "none"} /></IconButton>
            <IconButton label="Remover da playlist" onClick={() => removeSongFromPlaylist(selectedPlaylist.id, song)}><X /></IconButton>
          </motion.article>)}
        </div>
      </>}
    </>
  );
}
