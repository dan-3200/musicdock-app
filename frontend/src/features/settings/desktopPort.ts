export interface DesktopPort {
  SetSystemBarAppearance?(theme: "light" | "dark"): void;
  GetTrayIconEnabled(): Promise<boolean>;
  SetTrayIconEnabled(enabled: boolean): Promise<void>;
  Minimizar(): Promise<void>;
  WindowHide(): Promise<void>;
  CloseWindow(): Promise<void>;
}
