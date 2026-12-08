import { useQueueNavigation } from "./useQueueNavigation";
import { useCallback, useEffect, useRef, useState } from 'react';

import type { VideoResult } from "../../shared/track";
import type { PlaybackController, PlaybackPort } from "./playbackPort";

export type LoopMode = 'off' | 'all' | 'one';

export function usePlayer(playback: PlaybackPort) {
	const [queue, setQueue] = useState<VideoResult[]>([]);
	const [currentIndex, setCurrentIndex] = useState(-1);

	const [volume, setVolume] = useState(25);
	const [currentTime, setCurrentTime] = useState(0);
	const [duration, setDuration] = useState(0);
	const [isLoading, setIsLoading] = useState(false);
	const [isDownloading, setIsDownloading] = useState(false);
	const [isPaused, setIsPaused] = useState(true);
	const [error, setError] = useState<string | null>(null);

	// ─── Playback modes ───────────────────────────────────────────────────────
	const [autoplay, setAutoplay] = useState(true);
	const [shuffle, setShuffle] = useState(false);
	const [loop, setLoop] = useState<LoopMode>('off');

	const toggleAutoplay = useCallback(() => setAutoplay((v) => !v), []);
	const toggleShuffle = useCallback(() => setShuffle((v) => !v), []);
	const cycleLoop = useCallback(
		() => setLoop((m) => (m === 'off' ? 'all' : m === 'all' ? 'one' : 'off')),
		[],
	);

	const songRef = useRef<PlaybackController | null>(null);

	const liveRef = useRef({ queue, currentIndex, autoplay, shuffle, loop });
	useEffect(() => {
		liveRef.current = { queue, currentIndex, autoplay, shuffle, loop };
	}, [queue, currentIndex, autoplay, shuffle, loop]);

	const activeItem = currentIndex >= 0 ? (queue[currentIndex] ?? null) : null;
	const hasNext =
		queue.length > 0 &&
		(loop === 'all' || shuffle || currentIndex < queue.length - 1);
	const hasPrev =
		queue.length > 0 && (loop === 'all' || shuffle || currentIndex > 0);
	const isPlaying =
		!isLoading && !isPaused && !!activeItem;

	const { pickNextIndex, pickPrevIndex } = useQueueNavigation(liveRef);

	const enqueue = useCallback((video: VideoResult) => {
		setQueue((prev) =>
			prev.some((v) => v.id === video.id) ? prev : [...prev, video],
		);
	}, []);

	const enqueueAndPlay = useCallback((video: VideoResult) => {
		setQueue((prev) => {
			const existing = prev.findIndex((v) => v.id === video.id);
			if (existing >= 0) {
				setCurrentIndex(existing);
				return prev;
			}
			setCurrentIndex(prev.length);
			return [...prev, video];
		});
	}, []);

	const dequeue = useCallback((index: number) => {
		setQueue((prev) => prev.filter((_, i) => i !== index));
		setCurrentIndex((prev) => {
			if (index < prev) return prev - 1;
			if (index === prev) return -1;
			return prev;
		});
	}, []);

	const playAt = useCallback((index: number) => setCurrentIndex(index), []);
	const playNext = useCallback(() => {
		const next = pickNextIndex({ fromAutoEnd: false });
		if (next >= 0) setCurrentIndex(next);
	}, [pickNextIndex]);
	const playPrev = useCallback(() => {
		const prev = pickPrevIndex();
		if (prev >= 0) setCurrentIndex(prev);
	}, [pickPrevIndex]);

	const play = useCallback(async () => {
		const controller = songRef.current;
		if (!controller) return;
		setError(null);
		try {
			await controller.play();
		} catch (err) {
			if (songRef.current !== controller) return;
			if (err instanceof DOMException && err.name === 'AbortError') return;
			setIsLoading(false);
			setError('Não foi possível iniciar a reprodução.');
		}
	}, []);
	const pause = useCallback(() => {
		setIsPaused(true);
		songRef.current?.pause();
	}, []);
	const seek = useCallback((time: number) => {
		setCurrentTime(time);
		songRef.current?.seek(time);
	}, []);

	const download = useCallback(async () => {
		if (!activeItem) return;
		setIsDownloading(true);
		try {
			const path = await playback.SaveSongDialog();
			if (!path) return;
			await playback.DownloadSong(activeItem.url, path);
		} catch (err) {
			setError(String(err));
		} finally {
			setIsDownloading(false);
		}
	}, [activeItem, playback]);

	const activeURL = activeItem?.url;
	const volumeRef = useRef(volume);

	useEffect(() => {
		setIsPaused(true);
		setIsLoading(!!activeURL);
		setError(null);
		setCurrentTime(0);
		setDuration(0);
		if (!activeURL) return;

		let cancelled = false;
		let interval: ReturnType<typeof setInterval> | undefined;

		const load = async () => {
			try {
				const mediaUrl = await playback.GetAudioUrl(activeURL);
				if (cancelled) return;
				const controller = playback.createController(mediaUrl, {
					onError: () => {
						if (cancelled) return;
						setIsLoading(false);
						setIsPaused(true);
						setError('O stream de áudio foi interrompido. Tente novamente.');
					},
					onWaiting: () => {
						if (!cancelled) setIsLoading(true);
					},
					onCanPlay: () => {
						if (!cancelled) setIsLoading(false);
					},
					onPlaying: () => {
						if (cancelled) return;
						setIsLoading(false);
						setIsPaused(false);
					},
					onPause: () => {
						if (cancelled) return;
						setIsLoading(false);
						setIsPaused(true);
					},
					onEnded: () => {
						if (cancelled) return;
						setIsPaused(true);
						setIsLoading(false);

						const { autoplay, loop, currentIndex } = liveRef.current;
						const next = autoplay ? pickNextIndex({ fromAutoEnd: true }) : -1;
						if (loop === 'one' || next === currentIndex) {
							controller.seek(0);
							void play();
						} else if (next >= 0) {
							playAt(next);
						}
					},
				});
				controller.setVolume(volumeRef.current);
				songRef.current = controller;

				interval = setInterval(() => {
					setCurrentTime(controller.progress);
					setDuration(controller.duration);
				}, 500);

				if (liveRef.current.autoplay) void play();
			} catch (err) {
				if (cancelled) return;
				setIsLoading(false);
				setError(String(err));
			}
		};

		void load();
		return () => {
			cancelled = true;
			clearInterval(interval);
			songRef.current?.dispose();
			songRef.current = null;
		};
	}, [activeURL, pickNextIndex, play, playAt, playback]);

	useEffect(() => {
		volumeRef.current = volume;
		songRef.current?.setVolume(volume);
	}, [volume]);

	return {
		queue,
		currentIndex,
		activeItem,
		hasNext,
		hasPrev,
		enqueue,
		enqueueAndPlay,
		dequeue,
		playAt,
		playNext,
		playPrev,
		volume,
		setVolume,
		currentTime,
		duration,
		isLoading,
		isDownloading,
		isPlaying,
		isPaused,
		error,
		play,
		pause,
		seek,
		download,
		// new playback modes
		autoplay,
		shuffle,
		loop,
		toggleAutoplay,
		toggleShuffle,
		cycleLoop,
	};
}
