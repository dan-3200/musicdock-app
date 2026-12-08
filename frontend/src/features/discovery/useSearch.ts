import { useCallback, useEffect, useRef, useState } from 'react';
import { searchErrorMessage, type DiscoveryPort } from "./discoveryPort";
import type { VideoResult } from "../../shared/track";

export function useSearch(discovery: DiscoveryPort) {
	const [results, setResults] = useState<VideoResult[]>([]);
	const [isLoading, setIsLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [hasSearched, setHasSearched] = useState(false);
	const lastQuery = useRef('');
	const requestVersion = useRef(0);

	const search = useCallback(async (query: string) => {
		const cleanQuery = query.trim();
		if (!cleanQuery) return;

		lastQuery.current = cleanQuery;
		const currentRequest = ++requestVersion.current;
		setHasSearched(true);
		setResults([]);
		setError(null);
		setIsLoading(true);

		try {
			const data = await discovery.SearchVideos(cleanQuery);
			if (currentRequest !== requestVersion.current) return;
			setResults(data ?? []);
		} catch (error) {
			if (currentRequest !== requestVersion.current) return;
			setError(searchErrorMessage(error, 'Não foi possível buscar músicas agora.'));
		} finally {
			if (currentRequest === requestVersion.current) setIsLoading(false);
		}
	}, [discovery]);

	const retry = useCallback(() => {
		if (lastQuery.current) void search(lastQuery.current);
	}, [search]);

	return { results, isLoading, error, hasSearched, search, retry };
}

// ─── useSearchSuggestions ─────────────────────────────────────────────────────

export function useSearchSuggestions(discovery: DiscoveryPort, input: string) {
	const [suggestions, setSuggestions] = useState<string[]>([]);

	useEffect(() => {
		let disposed = false;
		if (input.trim().length <= 1) {
			setSuggestions([]);
			return () => {
				disposed = true;
			};
		}
		const timer = setTimeout(async () => {
			try {
				const nextSuggestions = await discovery.GetSearchSuggestions(input);
				if (!disposed) setSuggestions(nextSuggestions ?? []);
			} catch {
				if (!disposed) setSuggestions([]);
			}
		}, 300);
		return () => {
			disposed = true;
			clearTimeout(timer);
		};
	}, [discovery, input]);

	return suggestions;
}

