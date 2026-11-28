const SETTLE_MS = 50;

export function createLive(region: HTMLElement): (text: string) => void {
  let timer = 0;
  return (text) => {
    clearTimeout(timer);
    region.textContent = "";
    timer = window.setTimeout(() => {
      region.textContent = text;
    }, SETTLE_MS);
  };
}
