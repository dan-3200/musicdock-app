import { isSearchRateLimited, type DiscoveryPort } from "./discoveryPort";
import type { VideoResult } from "../../shared/track";

export async function searchRecommendationGroups(
  discovery: DiscoveryPort,
  queries: string[],
  isCancelled: () => boolean,
): Promise<VideoResult[][]> {
  const groups: VideoResult[][] = [];
  let lastError: unknown;
  for (const query of queries) {
    if (isCancelled()) break;
    try {
      groups.push(await discovery.SearchVideos(query) ?? []);
    } catch (error) {
      lastError = error;
      if (isSearchRateLimited(error)) break;
    }
  }
  if (!groups.some(group => group.length > 0) && lastError !== undefined) throw lastError;
  return groups;
}
