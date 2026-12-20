// Theme store: system | light | dark, applied as `.dark` on <html>.
export type ThemeMode = "system" | "light" | "dark";

class ThemeStore {
  mode = $state<ThemeMode>("system");
  systemDark = $state(false);
  private started = false;

  get resolved(): "light" | "dark" {
    if (this.mode === "system") return this.systemDark ? "dark" : "light";
    return this.mode;
  }

  init(): void {
    if (this.started || typeof window === "undefined") return;
    this.started = true;
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    this.systemDark = mq.matches;
    mq.addEventListener("change", (e) => {
      this.systemDark = e.matches;
      this.apply();
    });
    this.apply();
  }

  set(mode: string | null | undefined): void {
    this.mode = mode === "light" || mode === "dark" || mode === "system" ? mode : "system";
    this.apply();
  }

  apply(): void {
    if (typeof document === "undefined") return;
    const root = document.documentElement;
    const dark = this.resolved === "dark";
    root.classList.toggle("dark", dark);
    root.style.colorScheme = dark ? "dark" : "light";
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) {
      const bg = getComputedStyle(root).getPropertyValue("--bg").trim();
      if (bg) meta.setAttribute("content", bg);
    }
  }
}

export const theme = new ThemeStore();
