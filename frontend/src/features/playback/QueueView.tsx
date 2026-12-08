import { motion } from "framer-motion";
import { X } from "lucide-react";

import type { VideoResult } from "../../shared/track";

import { viewMotion, IconButton } from "../../shared/playerViewParts";

export function QueueView({ queue, currentIndex, isPlaying, playAt, dequeue }: {
  queue: VideoResult[];
  currentIndex: number;
  isPlaying: boolean;
  playAt: (index: number) => void;
  dequeue: (index: number) => void;
}) {
  return (
    <motion.div key="queue" className="view-motion library-view" {...viewMotion}>
      <div className="view-heading"><p className="eyebrow">SUA SESSÃO</p><h2>Fila de reprodução</h2><span>{queue.length} {queue.length === 1 ? "faixa" : "faixas"}</span></div>
      <div className="result-list">
        {queue.length === 0 ? <p className="empty-copy">A fila está vazia. Encontre algo novo.</p> : queue.map((song, index) => <motion.article layout className={`song-row ${index === currentIndex ? "song-row--active" : ""}`} key={song.id} initial={{ opacity: 0, x: -4 }} animate={{ opacity: 1, x: 0 }}>
          <span className="queue-number">{index === currentIndex && isPlaying ? <span className="equalizer" aria-label="Tocando"><i /><i /><i /></span> : String(index + 1).padStart(2, "0")}</span>
          <button type="button" className="song-row__main" onClick={() => playAt(index)}><strong>{song.title}</strong><span>{index === currentIndex ? "Selecionada" : "Toque para reproduzir"}</span></button>
          <IconButton label="Remover da fila" onClick={() => dequeue(index)}><X /></IconButton>
        </motion.article>) }
      </div>
    </motion.div>
  );
}
