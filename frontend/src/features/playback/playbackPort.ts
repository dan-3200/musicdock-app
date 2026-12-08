export interface PlaybackEvents {
  onError?: () => void;
  onWaiting?: () => void;
  onCanPlay?: () => void;
  onPlaying?: () => void;
  onPause?: () => void;
  onEnded?: () => void;
}

export interface PlaybackController {
  readonly progress: number;
  readonly duration: number;
  play(): Promise<void>;
  pause(): void;
  seek(seconds: number): void;
  setVolume(value: number): void;
  dispose(): void;
}

export interface PlaybackPort {
  GetAudioUrl(url: string): Promise<string>;
  SaveSongDialog(): Promise<string>;
  DownloadSong(url: string, path: string): Promise<void>;
  createController(url: string, events: PlaybackEvents): PlaybackController;
}
