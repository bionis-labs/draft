import type { LinkStatus } from "./link.ts";

export interface StripNeed {
  status: LinkStatus;
  unsaved: boolean;
  error: string;
}

export function keepsStrip(need: StripNeed): boolean {
  return need.status !== "" || need.unsaved || need.error !== "";
}
