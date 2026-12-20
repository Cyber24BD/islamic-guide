// Command palette / global search overlay state.
class PaletteStore {
  open = $state(false);
  query = $state("");

  show(query = ""): void {
    this.query = query;
    this.open = true;
  }

  hide(): void {
    this.open = false;
  }
}

export const palette = new PaletteStore();
