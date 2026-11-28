import type { Selection } from "./multi-engine.ts";

const GROUP_MS = 500;
const MAX_STEPS = 100;

export type StepKind = "type" | "other";

export interface Step {
  group: number;
  kind: StepKind;
  time: number;
  beforeValue: string;
  afterValue: string;
  before: Selection;
  after: Selection;
}

export interface Replay {
  goal: string;
  selection: Selection;
}

export class History {
  private steps: Step[] = [];
  private pointer = 0;
  private counter = 0;

  isEmpty(): boolean {
    return this.steps.length === 0;
  }

  clear(): void {
    this.steps = [];
    this.pointer = 0;
  }

  record(step: Omit<Step, "group">): void {
    const previous = this.steps[this.pointer - 1];
    const joins =
      step.kind === "type" &&
      this.pointer === this.steps.length &&
      previous !== undefined &&
      previous.kind === "type" &&
      step.time - previous.time < GROUP_MS &&
      step.beforeValue === previous.afterValue;
    this.counter += 1;
    const group = joins && previous !== undefined ? previous.group : this.counter;
    this.steps = this.steps.slice(Math.max(0, this.pointer - MAX_STEPS + 1), this.pointer);
    this.steps.push({ ...step, group });
    this.pointer = this.steps.length;
  }

  replay(redo: boolean, valueBeforeHistory: string): Replay | null {
    const top = redo ? this.steps[this.pointer] : this.steps[this.pointer - 1];
    if (top === undefined || valueBeforeHistory !== (redo ? top.beforeValue : top.afterValue)) return null;
    let count = 0;
    while ((redo ? this.steps[this.pointer + count] : this.steps[this.pointer - 1 - count])?.group === top.group) count += 1;
    const last = redo ? this.steps[this.pointer + count - 1] : this.steps[this.pointer - count];
    if (last === undefined) return null;
    this.pointer += redo ? count : -count;
    return redo ? { goal: last.afterValue, selection: last.after } : { goal: last.beforeValue, selection: last.before };
  }
}
