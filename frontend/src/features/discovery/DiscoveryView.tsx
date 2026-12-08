import type { Dispatch, RefObject, SetStateAction } from "react";
import { motion } from "framer-motion";
import { Loader2, Plus, RefreshCw, Search, Sparkles, X } from "lucide-react";

import type { VideoResult } from "../../shared/track";

import { viewMotion, IconButton, SongArtwork, SaveActions } from "../../shared/playerViewParts";

type DiscoverSection = "recommended" | "search";

export function DiscoveryView({ discoverSection, hasRecommendationSignals, refreshRecommendations, recommendationsLoading, setDiscoverSection, submitSearch, inputRef, query, setShowSuggestions, setQuery, showSuggestions, suggestions, searchLoading, searchError, retrySearch, hasSearched, results, queueIds, activeItem, isPlaying, enqueueAndPlay, isLiked, toggleLike, setPlaylistTarget, enqueue, recommendations, recommendationsError }: {
  discoverSection: DiscoverSection;
  hasRecommendationSignals: boolean;
  refreshRecommendations: () => void;
  recommendationsLoading: boolean;
  setDiscoverSection: Dispatch<SetStateAction<DiscoverSection>>;
  submitSearch: (value?: string) => void;
  inputRef: RefObject<HTMLInputElement | null>;
  query: string;
  setShowSuggestions: Dispatch<SetStateAction<boolean>>;
  setQuery: Dispatch<SetStateAction<string>>;
  showSuggestions: boolean;
  suggestions: string[];
  searchLoading: boolean;
  searchError: string | null;
  retrySearch: () => void;
  hasSearched: boolean;
  results: VideoResult[];
  queueIds: Set<string>;
  activeItem: VideoResult | null;
  isPlaying: boolean;
  enqueueAndPlay: (video: VideoResult) => void;
  isLiked: (songOrId: string | VideoResult) => boolean;
  toggleLike: (song: VideoResult) => void;
  setPlaylistTarget: Dispatch<SetStateAction<VideoResult | null>>;
  enqueue: (video: VideoResult) => void;
  recommendations: VideoResult[];
  recommendationsError: string | null;
}) {
  return (
    <motion.div key="search" className="view-motion library-view" {...viewMotion}>
      <div className="view-heading view-heading--with-action">
        <div><p className="eyebrow">DESCOBRIR</p><h2>{discoverSection === "recommended" ? "Feito para você" : "O que você quer ouvir?"}</h2></div>
        {discoverSection === "recommended" && hasRecommendationSignals && (
          <button type="button" className="text-action text-action--icon" onClick={refreshRecommendations} disabled={recommendationsLoading}>
            <RefreshCw className={recommendationsLoading ? "animate-spin" : ""} /> Atualizar
          </button>
        )}
      </div>
      <div className="section-tabs" role="tablist" aria-label="Descobrir músicas">
        <button type="button" role="tab" aria-selected={discoverSection === "recommended"} className={discoverSection === "recommended" ? "is-active" : ""} onClick={() => setDiscoverSection("recommended")}><Sparkles /> Para você</button>
        <button type="button" role="tab" aria-selected={discoverSection === "search"} className={discoverSection === "search" ? "is-active" : ""} onClick={() => setDiscoverSection("search")}><Search /> Buscar</button>
      </div>

      <SearchResults discoverSection={discoverSection} hasRecommendationSignals={hasRecommendationSignals} recommendationsLoading={recommendationsLoading} submitSearch={submitSearch} inputRef={inputRef} query={query} setShowSuggestions={setShowSuggestions} setQuery={setQuery} suggestions={showSuggestions ? suggestions.slice(0, 4) : []} searchLoading={searchLoading} searchError={searchError} retrySearch={retrySearch} hasSearched={hasSearched} results={results} queueIds={queueIds} activeItem={activeItem} isPlaying={isPlaying} enqueueAndPlay={enqueueAndPlay} isLiked={isLiked} toggleLike={toggleLike} setPlaylistTarget={setPlaylistTarget} enqueue={enqueue} recommendations={recommendations} recommendationsError={recommendationsError} />
    </motion.div>
  );
}

function SearchResults({ discoverSection, hasRecommendationSignals, recommendationsLoading, submitSearch, inputRef, query, setShowSuggestions, setQuery, suggestions, searchLoading, searchError, retrySearch, hasSearched, results, queueIds, activeItem, isPlaying, enqueueAndPlay, isLiked, toggleLike, setPlaylistTarget, enqueue, recommendations, recommendationsError }: {
  discoverSection: DiscoverSection;
  hasRecommendationSignals: boolean;
  recommendationsLoading: boolean;
  submitSearch: (value?: string) => void;
  inputRef: RefObject<HTMLInputElement | null>;
  query: string;
  setShowSuggestions: Dispatch<SetStateAction<boolean>>;
  setQuery: Dispatch<SetStateAction<string>>;
  suggestions: string[];
  searchLoading: boolean;
  searchError: string | null;
  retrySearch: () => void;
  hasSearched: boolean;
  results: VideoResult[];
  queueIds: Set<string>;
  activeItem: VideoResult | null;
  isPlaying: boolean;
  enqueueAndPlay: (video: VideoResult) => void;
  isLiked: (songOrId: string | VideoResult) => boolean;
  toggleLike: (song: VideoResult) => void;
  setPlaylistTarget: Dispatch<SetStateAction<VideoResult | null>>;
  enqueue: (video: VideoResult) => void;
  recommendations: VideoResult[];
  recommendationsError: string | null;
}) {
  return (
    <>
{discoverSection === "search" ? <>
        <form className="search-box" onSubmit={(event) => { event.preventDefault(); submitSearch(); }}>
          <button type="submit" aria-label="Buscar" title="Buscar"><Search aria-hidden="true" /></button>
          <input ref={inputRef} value={query} onFocus={() => setShowSuggestions(true)} onBlur={() => setTimeout(() => setShowSuggestions(false), 120)} onChange={(event) => setQuery(event.target.value)} placeholder="Artista, música ou álbum" aria-label="Buscar música" />
          {query && <button type="button" aria-label="Limpar busca" onMouseDown={(event) => event.preventDefault()} onClick={() => { setQuery(""); inputRef.current?.focus(); }}><X /></button>}
        </form>
        {suggestions.length > 0 && (
          <div className="suggestions">{suggestions.map((suggestion) => <button type="button" key={suggestion} onMouseDown={(event) => event.preventDefault()} onClick={() => submitSearch(suggestion)}>{suggestion}</button>)}</div>
        )}
        <div className="result-list">
          {searchLoading ? (
            <div className="empty-state"><Loader2 className="animate-spin" /><strong>Buscando músicas</strong></div>
          ) : searchError ? (
            <div className="empty-state empty-state--error" role="alert">
              <Search /><strong>Busca indisponível</strong><p>{searchError}</p>
              <button type="button" className="text-action" onClick={retrySearch}>Tentar novamente</button>
            </div>
          ) : hasSearched && results.length === 0 ? (
            <div className="empty-state"><Search /><strong>Nenhum resultado</strong><p>Tente usar outro artista ou nome de música.</p></div>
          ) : !hasSearched ? (
            <p className="empty-copy">Busque algo para ver resultados.</p>
          ) : results.map((song) => {
            const queued = queueIds.has(song.id);
            return <motion.article layout className="song-row" key={song.id} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
              <SongArtwork song={song} playing={activeItem?.id === song.id && isPlaying} size="small" />
              <button type="button" className="song-row__main" onClick={() => enqueueAndPlay(song)}><strong>{song.title}</strong><span>{queued ? "Na fila" : "Toque para ouvir agora"}</span></button>
              <SaveActions song={song} liked={isLiked(song)} onToggleLike={toggleLike} onAddToPlaylist={setPlaylistTarget} />
              <IconButton label={queued ? "Já está na fila" : "Adicionar à fila"} onClick={() => enqueue(song)} disabled={queued}><Plus /></IconButton>
            </motion.article>;
          })}
        </div>
      </> : (
        <div className="result-list recommendations-list">
          {!hasRecommendationSignals ? (
            <div className="empty-state"><Sparkles /><strong>Ensine seus gostos ao MusicDock</strong><p>Curta ou reproduza algumas músicas para receber recomendações personalizadas.</p></div>
          ) : recommendationsLoading && recommendations.length === 0 ? (
            <div className="empty-state"><Loader2 className="animate-spin" /><strong>Preparando recomendações</strong></div>
          ) : recommendationsError && recommendations.length === 0 ? (
            <div className="empty-state empty-state--error"><Sparkles /><strong>Recomendações indisponíveis</strong><p>{recommendationsError}</p></div>
          ) : recommendations.length === 0 ? (
            <div className="empty-state"><Sparkles /><strong>Nenhuma novidade encontrada</strong><p>Tente atualizar usando outras músicas da sua biblioteca.</p></div>
          ) : recommendations.map((song) => {
            const queued = queueIds.has(song.id);
            return <motion.article layout className="song-row" key={song.id} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
              <SongArtwork song={song} playing={activeItem?.id === song.id && isPlaying} size="small" />
              <button type="button" className="song-row__main" onClick={() => enqueueAndPlay(song)}><strong>{song.title}</strong><span>{queued ? "Na fila" : "Recomendação personalizada"}</span></button>
              <SaveActions song={song} liked={isLiked(song)} onToggleLike={toggleLike} onAddToPlaylist={setPlaylistTarget} />
              <IconButton label={queued ? "Já está na fila" : "Adicionar à fila"} onClick={() => enqueue(song)} disabled={queued}><Plus /></IconButton>
            </motion.article>;
          })}
        </div>
      )}
    </>
  );
}
