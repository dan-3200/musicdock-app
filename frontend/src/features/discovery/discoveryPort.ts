import type { VideoResult } from "../../shared/track";

export interface DiscoveryPort {
  SearchVideos(query: string): Promise<VideoResult[] | null>;
  GetSearchSuggestions(query: string): Promise<string[] | null>;
}

const searchRateLimitMessage = "YouTube limitou temporariamente a busca";

export function isSearchRateLimited(error: unknown): boolean {
  return String(error).includes(searchRateLimitMessage);
}

export function searchErrorMessage(error: unknown, fallback: string): string {
  return isSearchRateLimited(error) ? `${searchRateLimitMessage}. Tente novamente em instantes.` : fallback;
}
