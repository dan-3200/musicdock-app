import type { Dispatch, SetStateAction } from "react";
import { motion } from "framer-motion";
import { Moon, Settings, Sun } from "lucide-react";


import { viewMotion } from "../../shared/playerViewParts";

type ThemeMode = "light" | "dark";

export function PlayerSettingsView({ theme, setTheme, trayIconEnabled, toggleTrayIcon, settingsError, showTraySettings = true }: {
  theme: ThemeMode;
  setTheme: Dispatch<SetStateAction<ThemeMode>>;
  trayIconEnabled: boolean;
  toggleTrayIcon: () => Promise<void>;
  settingsError: string | null;
  showTraySettings?: boolean;
}) {
  return (
    <motion.div key="settings" className="view-motion settings-view" {...viewMotion}>
      <div className="view-heading"><p className="eyebrow">PREFERÊNCIAS</p><h2>Configurações</h2><span>Personalize a aparência e o comportamento do app.</span></div>

      <section className="settings-group" aria-labelledby="appearance-heading">
        <div className="settings-group__heading">
          <span className="settings-group__icon"><Sun aria-hidden="true" /></span>
          <div><h3 id="appearance-heading">Aparência</h3><p>Escolha como o MusicDock aparece.</p></div>
        </div>
        <div className="theme-options" aria-label="Tema do aplicativo">
          <button type="button" className={theme === "light" ? "is-selected" : ""} aria-pressed={theme === "light"} onClick={() => setTheme("light")}><Sun /><span><strong>Claro</strong><small>Fundo branco</small></span></button>
          <button type="button" className={theme === "dark" ? "is-selected" : ""} aria-pressed={theme === "dark"} onClick={() => setTheme("dark")}><Moon /><span><strong>Escuro</strong><small>Fundo preto</small></span></button>
        </div>
      </section>

      {showTraySettings && <section className="settings-group" aria-labelledby="system-heading">
        <div className="settings-row">
          <div className="settings-group__heading">
            <span className="settings-group__icon"><Settings aria-hidden="true" /></span>
            <div><h3 id="system-heading">Ícone na bandeja</h3><p>Mantenha acesso rápido ao MusicDock.</p></div>
          </div>
          <button type="button" role="switch" aria-checked={trayIconEnabled} className={`setting-switch ${trayIconEnabled ? "is-on" : ""}`} onClick={toggleTrayIcon}><span /></button>
        </div>
        {settingsError && <p className="settings-error" role="alert">{settingsError}</p>}
      </section>}

      <p className="settings-version">MUSICDOCK · CONFIGURAÇÕES SALVAS NESTE DISPOSITIVO</p>
    </motion.div>
  );
}
