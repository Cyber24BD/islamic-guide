// System/hardware back handling: overlays and readers register cancelable handlers.
// The first handler on the stack that returns true consumes the back action;
// otherwise the router pops the navigation stack.

type BackHandler = () => boolean | void;

let nextId = 1;
const handlers: { id: number; fn: BackHandler }[] = [];

/** Registers a back handler and returns an unregister function. */
export function pushBackHandler(fn: BackHandler): () => void {
  const id = nextId++;
  handlers.push({ id, fn });
  return () => {
    const idx = handlers.findIndex((h) => h.id === id);
    if (idx >= 0) handlers.splice(idx, 1);
  };
}

/** Runs the top-most back handler, if any. */
export function runTopBackHandler(): boolean {
  while (handlers.length > 0) {
    const top = handlers[handlers.length - 1];
    const consumed = top.fn();
    if (consumed !== false) return true;
    // Handler declined: drop it so back never gets stuck.
    handlers.splice(handlers.length - 1, 1);
  }
  return false;
}

export function hasBackHandlers(): boolean {
  return handlers.length > 0;
}
