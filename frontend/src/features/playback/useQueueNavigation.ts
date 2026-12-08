import { useCallback, type RefObject } from 'react';
import type { VideoResult } from "../../shared/track";
import type { LoopMode } from "./usePlayer";

export function useQueueNavigation(liveRef: RefObject<{ queue: VideoResult[]; currentIndex: number; shuffle: boolean; loop: LoopMode }>) {
	// ─── Helpers for next index ───────────────────────────────────────────────
	const pickNextIndex = useCallback((opts: { fromAutoEnd: boolean }) => {
		const {
			queue: q,
			currentIndex: ci,
			shuffle: sh,
			loop: lp,
		} = liveRef.current;
		if (q.length === 0) return -1;

		if (opts.fromAutoEnd && lp === 'one') return ci;

		if (sh) {
			if (q.length === 1) return lp === 'off' && opts.fromAutoEnd ? -1 : 0;
			let next = ci;
			while (next === ci) next = Math.floor(Math.random() * q.length);
			return next;
		}

		if (ci + 1 < q.length) return ci + 1;
		if (lp === 'all') return 0;
		return -1;
	}, [liveRef]);

	const pickPrevIndex = useCallback(() => {
		const {
			queue: q,
			currentIndex: ci,
			shuffle: sh,
			loop: lp,
		} = liveRef.current;
		if (q.length === 0) return -1;

		if (sh) {
			if (q.length === 1) return 0;
			let prev = ci;
			while (prev === ci) prev = Math.floor(Math.random() * q.length);
			return prev;
		}

		if (ci - 1 >= 0) return ci - 1;
		if (lp === 'all') return q.length - 1;
		return ci;
	}, [liveRef]);

	return { pickNextIndex, pickPrevIndex };
}
