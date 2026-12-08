import type { StoragePort } from "../shared/storagePort";

export const browserStorage: StoragePort = {
  getItem: (key) => window.localStorage.getItem(key),
  setItem: (key, value) => window.localStorage.setItem(key, value),
  subscribe(key, onChange) {
    const handleStorage = (event: StorageEvent) => {
      if (event.key === key) onChange(event.newValue);
    };
    window.addEventListener("storage", handleStorage);
    return () => window.removeEventListener("storage", handleStorage);
  },
};
