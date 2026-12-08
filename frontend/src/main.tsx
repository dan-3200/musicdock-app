import './tailwind.css'
import './musicdock-theme.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { MusicGadgetView } from "./app/MusicGadgetView";

import { NativeCommands } from "./infra/commands.native";
import { SongController } from "./infra/song.controller";
import { browserStorage } from "./infra/browserStorage";
import type { PlaybackPort } from "./features/playback/playbackPort";

const playback: PlaybackPort = {
   GetAudioUrl: NativeCommands.GetAudioUrl,
   SaveSongDialog: NativeCommands.SaveSongDialog,
   DownloadSong: NativeCommands.DownloadSong,
   createController: (url, events) => new SongController(url, events),
};

createRoot(document.getElementById('root')!).render(
   <StrictMode>
      <MusicGadgetView discovery={NativeCommands} playback={playback} desktop={NativeCommands} storage={browserStorage} />
   </StrictMode>,
)