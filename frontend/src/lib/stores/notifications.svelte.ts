// Toasts and the reminder/notification feed.
export type ToastKind = "info" | "success" | "error" | "danger" | "warning";

export interface Toast {
  id: number;
  kind: ToastKind;
  message: string;
}

export interface Reminder {
  id: number;
  module: string;
  entityId: number;
  title: string;
  body: string;
  dueDate?: string;
  dueTime?: string;
  read: boolean;
  at: string;
}

let nextToast = 1;
let nextReminder = 1;

class NotificationsStore {
  toasts = $state<Toast[]>([]);
  reminders = $state<Reminder[]>([]);
  panelOpen = $state(false);

  get unread(): number {
    return this.reminders.reduce((n, r) => n + (r.read ? 0 : 1), 0);
  }

  toast(message: string, kind: Toast["kind"] = "info", ms = 3200): number {
    const id = nextToast++;
    this.toasts = [...this.toasts, { id, kind, message }];
    if (ms > 0) {
      setTimeout(() => this.dismiss(id), ms);
    }
    return id;
  }

  dismiss(id: number): void {
    this.toasts = this.toasts.filter((t) => t.id !== id);
  }

  pushReminder(input: Omit<Reminder, "id" | "read" | "at">): void {
    const item: Reminder = {
      ...input,
      id: nextReminder++,
      read: false,
      at: new Date().toISOString(),
    };
    this.reminders = [item, ...this.reminders].slice(0, 40);
    this.toast(input.title, "info", 4500);
  }

  markAllRead(): void {
    this.reminders = this.reminders.map((r) => ({ ...r, read: true }));
  }

  clearReminders(): void {
    this.reminders = [];
  }

  togglePanel(open?: boolean): void {
    this.panelOpen = open ?? !this.panelOpen;
    if (this.panelOpen) this.markAllRead();
  }
}

export const notify = new NotificationsStore();
