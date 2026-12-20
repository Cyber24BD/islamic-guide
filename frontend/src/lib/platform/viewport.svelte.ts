// Viewport breakpoint store (mobile shell below 900 px).
class ViewportStore {
  isMobile = $state(false);
  private started = false;

  init(): void {
    if (this.started || typeof window === "undefined") return;
    this.started = true;
    const mq = window.matchMedia("(max-width: 899px)");
    this.isMobile = mq.matches;
    mq.addEventListener("change", (e) => {
      this.isMobile = e.matches;
    });
  }
}

export const viewport = new ViewportStore();
