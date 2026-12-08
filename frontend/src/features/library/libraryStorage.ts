import type { StoragePort } from "../../shared/storagePort";
import type { VideoResult } from "../../shared/track";
import type { Playlist, LibraryState } from "./useLibrary";

export const LIBRARY_STORAGE_KEY = 'musicdock.library.v1';
const LIBRARY_VERSION = 1 as const;
export const MAX_SONGS_PER_COLLECTION = 10_000;
export const MAX_PLAYLISTS = 1_000;
const MAX_PLAYLIST_NAME_LENGTH = 100;

export function readLibrary(storage: StoragePort): LibraryState {
	try {
		return parseLibrary(storage.getItem(LIBRARY_STORAGE_KEY));
	} catch {
		return emptyLibrary();
	}
}

export function writeLibrary(storage: StoragePort, library: LibraryState): void {
	try {
		storage.setItem(LIBRARY_STORAGE_KEY, JSON.stringify(library));
	} catch {
		// A biblioteca permanece utilizavel em memoria se o WebView bloquear ou lotar o storage.
	}
}

export function parseLibrary(raw: string | null): LibraryState {
	if (!raw) return emptyLibrary();

	try {
		const parsed: unknown = JSON.parse(raw);
		if (!isRecord(parsed)) return emptyLibrary();

		const likedSongs = parseSongs(parsed.likedSongs);
		const playlists: Playlist[] = [];
		const knownIds = new Set<string>();
		const storedPlaylists = Array.isArray(parsed.playlists)
			? parsed.playlists.slice(0, MAX_PLAYLISTS)
			: [];

		for (const value of storedPlaylists) {
			const playlist = parsePlaylist(value, knownIds);
			if (!playlist) continue;
			knownIds.add(playlist.id);
			playlists.push(playlist);
		}

		return { version: LIBRARY_VERSION, likedSongs, playlists };
	} catch {
		return emptyLibrary();
	}
}

function parsePlaylist(value: unknown, knownIds: Set<string>): Playlist | null {
	if (!isRecord(value)) return null;
	const name = normalizePlaylistName(value.name);
	if (!name) return null;

	const storedId = typeof value.id === 'string' ? value.id.trim() : '';
	const id = storedId && !knownIds.has(storedId)
		? storedId
		: createUniquePlaylistId(knownIds);
	const createdAt = parseTimestamp(value.createdAt, Date.now());
	const updatedAt = Math.max(createdAt, parseTimestamp(value.updatedAt, createdAt));
	const songsSource = Array.isArray(value.songs) ? value.songs : value.tracks;

	return {
		id,
		name,
		songs: parseSongs(songsSource),
		createdAt,
		updatedAt,
	};
}

function parseSongs(value: unknown): VideoResult[] {
	if (!Array.isArray(value)) return [];
	const songs: VideoResult[] = [];
	const knownIds = new Set<string>();

	for (const item of value.slice(0, MAX_SONGS_PER_COLLECTION)) {
		const song = parseSong(item);
		if (!song || knownIds.has(song.id)) continue;
		knownIds.add(song.id);
		songs.push(song);
	}
	return songs;
}

export function parseSong(value: unknown): VideoResult | null {
	if (!isRecord(value)) return null;
	const id = typeof value.id === 'string' ? value.id.trim() : '';
	const title = typeof value.title === 'string' ? value.title.trim() : '';
	const url = typeof value.url === 'string' ? value.url.trim() : '';
	if (!id || !title || !url) return null;

	return {
		id,
		title,
		url,
		thumbnail: typeof value.thumbnail === 'string' ? value.thumbnail.trim() : '',
	};
}

export function normalizePlaylistName(value: unknown): string {
	if (typeof value !== 'string') return '';
	return value.trim().replace(/\s+/g, ' ').slice(0, MAX_PLAYLIST_NAME_LENGTH);
}

function parseTimestamp(value: unknown, fallback: number): number {
	return typeof value === 'number' && Number.isFinite(value) && value >= 0
		? value
		: fallback;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null;
}

export function emptyLibrary(): LibraryState {
	return { version: LIBRARY_VERSION, likedSongs: [], playlists: [] };
}

let playlistIdSequence = 0;

export function createUniquePlaylistId(knownIds: Set<string>): string {
	let id: string;
	do {
		playlistIdSequence += 1;
		const uuid = globalThis.crypto?.randomUUID?.();
		id = uuid ?? `playlist-${Date.now().toString(36)}-${playlistIdSequence.toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
	} while (knownIds.has(id));
	return id;
}

