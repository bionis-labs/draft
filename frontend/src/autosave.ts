export type Save = (id: string, body: string) => Promise<void>;

export class Autosaver {
  private timer: ReturnType<typeof setTimeout> | null = null;
  private pending: { id: string; body: string } | null = null;
  private inflight: Promise<void> = Promise.resolve();
  private busy = 0;
  private readonly save: Save;
  private readonly onError: (error: unknown) => void;
  private readonly delayMs: number;

  constructor(save: Save, onError: (error: unknown) => void, delayMs = 150) {
    this.save = save;
    this.onError = onError;
    this.delayMs = delayMs;
  }

  schedule(id: string, body: string): void {
    if (this.pending !== null && this.pending.id !== id) void this.flush();
    this.pending = { id, body };
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.flush(), this.delayMs);
  }

  isIdle(): boolean {
    return this.pending === null && this.busy === 0;
  }

  flush(): Promise<void> {
    if (this.timer !== null) clearTimeout(this.timer);
    this.timer = null;
    const job = this.pending;
    this.pending = null;
    if (job !== null) {
      this.busy += 1;
      this.inflight = this.inflight
        .then(() => this.save(job.id, job.body))
        .catch((error: unknown) => this.onError(error))
        .finally(() => {
          this.busy -= 1;
        });
    }
    return this.inflight;
  }
}
