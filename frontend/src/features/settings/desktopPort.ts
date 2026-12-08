export interface DesktopPort {
  GetTrayIconEnabled(): Promise<boolean>;
  SetTrayIconEnabled(enabled: boolean): Promise<void>;
  Minimizar(): Promise<void>;
  WindowHide(): Promise<void>;
  CloseWindow(): Promise<void>;
}
