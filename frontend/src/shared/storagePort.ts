export interface StoragePort {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  subscribe(key: string, onChange: (value: string | null) => void): () => void;
}
