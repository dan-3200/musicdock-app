import type { VideoResult } from "../../shared/track";

export interface DiscoveryPort {
  SearchVideos(query: string): Promise<VideoResult[] | null>;
  GetSearchSuggestions(query: string): Promise<string[] | null>;
}
