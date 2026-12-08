import type { StoragePort } from "../../shared/storagePort";
import { createUniquePlaylistId, readLibrary, writeLibrary, parseSong, normalizePlaylistName, parseLibrary, LIBRARY_STORAGE_KEY, MAX_PLAYLISTS, MAX_SONGS_PER_COLLECTION } from "./libraryStorage";
import { useCallback, useEffect, useMemo, useState } from 'react';
import type { VideoResult } from "../../shared/track";

export interface Playlist {
	id: string;
	name: string;
	songs: VideoResult[];
	createdAt: number;
	updatedAt: number;
}

export interface LibraryState {
	version: 1;
	likedSongs: VideoResult[];
	playlists: Playlist[];
}

export interface UseLibraryResult {
	likedSongs: VideoResult[];
	likedSongIds: ReadonlySet<string>;
	playlists: Playlist[];
	isLiked: (songOrId: VideoResult | string) => boolean;
	likeSong: (song: VideoResult) => void;
	unlikeSong: (songOrId: VideoResult | string) => void;
	toggleLike: (song: VideoResult) => void;
	clearLikedSongs: () => void;
	createPlaylist: (name: string) => Playlist | null;
	renamePlaylist: (playlistId: string, name: string) => void;
	deletePlaylist: (playlistId: string) => void;
	addSongToPlaylist: (playlistId: string, song: VideoResult) => void;
	removeSongFromPlaylist: (playlistId: string, songOrId: VideoResult | string) => void;
	isSongInPlaylist: (playlistId: string, songOrId: VideoResult | string) => boolean;
}

export function useLibrary(storage: StoragePort): UseLibraryResult {
	const [library, setLibrary] = useState<LibraryState>(() => readLibrary(storage));

	useEffect(() => {
		writeLibrary(storage, library);
	}, [library, storage]);

	useEffect(() => storage.subscribe(LIBRARY_STORAGE_KEY, (value) => {
		setLibrary(parseLibrary(value));
	}), [storage]);

	const likedSongIds = useMemo(
		() => new Set(library.likedSongs.map((song) => song.id)),
		[library.likedSongs],
	);

	const isLiked = useCallback(
		(songOrId: VideoResult | string) => likedSongIds.has(getSongId(songOrId)),
		[likedSongIds],
	);

	const likeSong = useCallback((song: VideoResult) => {
		const normalizedSong = parseSong(song);
		if (!normalizedSong) return;

		setLibrary((current) => {
			if (current.likedSongs.some((liked) => liked.id === normalizedSong.id)) return current;
			return {
				...current,
				likedSongs: [normalizedSong, ...current.likedSongs].slice(0, MAX_SONGS_PER_COLLECTION),
			};
		});
	}, []);

	const unlikeSong = useCallback((songOrId: VideoResult | string) => {
		const songId = getSongId(songOrId);
		if (!songId) return;

		setLibrary((current) => {
			const likedSongs = current.likedSongs.filter((song) => song.id !== songId);
			return likedSongs.length === current.likedSongs.length
				? current
				: { ...current, likedSongs };
		});
	}, []);

	const toggleLike = useCallback((song: VideoResult) => {
		const normalizedSong = parseSong(song);
		if (!normalizedSong) return;

		setLibrary((current) => {
			const alreadyLiked = current.likedSongs.some((liked) => liked.id === normalizedSong.id);
			return {
				...current,
				likedSongs: alreadyLiked
					? current.likedSongs.filter((liked) => liked.id !== normalizedSong.id)
					: [normalizedSong, ...current.likedSongs].slice(0, MAX_SONGS_PER_COLLECTION),
			};
		});
	}, []);

	const clearLikedSongs = useCallback(() => {
		setLibrary((current) => current.likedSongs.length === 0
			? current
			: { ...current, likedSongs: [] });
	}, []);

	const createPlaylist = useCallback((name: string): Playlist | null => {
		const normalizedName = normalizePlaylistName(name);
		if (!normalizedName || library.playlists.length >= MAX_PLAYLISTS) return null;

		const now = Date.now();
		const playlist: Playlist = {
			id: createUniquePlaylistId(new Set(library.playlists.map(({ id }) => id))),
			name: normalizedName,
			songs: [],
			createdAt: now,
			updatedAt: now,
		};

		setLibrary((current) => current.playlists.length >= MAX_PLAYLISTS
			? current
			: { ...current, playlists: [...current.playlists, playlist] });
		return playlist;
	}, [library.playlists]);

	const renamePlaylist = useCallback((playlistId: string, name: string) => {
		const normalizedName = normalizePlaylistName(name);
		if (!playlistId || !normalizedName) return;

		setLibrary((current) => updatePlaylist(current, playlistId, (playlist) => {
			if (playlist.name === normalizedName) return playlist;
			return { ...playlist, name: normalizedName, updatedAt: Date.now() };
		}));
	}, []);

	const deletePlaylist = useCallback((playlistId: string) => {
		if (!playlistId) return;
		setLibrary((current) => {
			const playlists = current.playlists.filter((playlist) => playlist.id !== playlistId);
			return playlists.length === current.playlists.length
				? current
				: { ...current, playlists };
		});
	}, []);

	const addSongToPlaylist = useCallback((playlistId: string, song: VideoResult) => {
		const normalizedSong = parseSong(song);
		if (!playlistId || !normalizedSong) return;

		setLibrary((current) => updatePlaylist(current, playlistId, (playlist) => {
			if (
				playlist.songs.length >= MAX_SONGS_PER_COLLECTION ||
				playlist.songs.some((item) => item.id === normalizedSong.id)
			) return playlist;

			return {
				...playlist,
				songs: [...playlist.songs, normalizedSong],
				updatedAt: Date.now(),
			};
		}));
	}, []);

	const removeSongFromPlaylist = useCallback((
		playlistId: string,
		songOrId: VideoResult | string,
	) => {
		const songId = getSongId(songOrId);
		if (!playlistId || !songId) return;

		setLibrary((current) => updatePlaylist(current, playlistId, (playlist) => {
			const songs = playlist.songs.filter((song) => song.id !== songId);
			return songs.length === playlist.songs.length
				? playlist
				: { ...playlist, songs, updatedAt: Date.now() };
		}));
	}, []);

	const isSongInPlaylist = useCallback((
		playlistId: string,
		songOrId: VideoResult | string,
	) => {
		const songId = getSongId(songOrId);
		return library.playlists.some(
			(playlist) => playlist.id === playlistId && playlist.songs.some((song) => song.id === songId),
		);
	}, [library.playlists]);

	return {
		likedSongs: library.likedSongs,
		likedSongIds,
		playlists: library.playlists,
		isLiked,
		likeSong,
		unlikeSong,
		toggleLike,
		clearLikedSongs,
		createPlaylist,
		renamePlaylist,
		deletePlaylist,
		addSongToPlaylist,
		removeSongFromPlaylist,
		isSongInPlaylist,
	};
}

function updatePlaylist(
	library: LibraryState,
	playlistId: string,
	update: (playlist: Playlist) => Playlist,
): LibraryState {
	const index = library.playlists.findIndex((playlist) => playlist.id === playlistId);
	if (index < 0) return library;

	const currentPlaylist = library.playlists[index];
	const nextPlaylist = update(currentPlaylist);
	if (nextPlaylist === currentPlaylist) return library;

	const playlists = [...library.playlists];
	playlists[index] = nextPlaylist;
	return { ...library, playlists };
}

function getSongId(songOrId: VideoResult | string): string {
	return (typeof songOrId === 'string' ? songOrId : songOrId.id).trim();
}
