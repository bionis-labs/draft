import { tokenize, toHtml } from "./highlight.ts";

export interface Highlighter {
  render(syntax: string, language: string, text: string): void;
  sync(): void;
}

export function createHighlighter(note: HTMLTextAreaElement, layer: HTMLElement): Highlighter {
  function sync(): void {
    layer.style.width = `${note.clientWidth}px`;
    layer.style.transform = `translateY(${-note.scrollTop}px)`;
  }

  note.addEventListener("scroll", sync);
  new ResizeObserver(sync).observe(note);

  return {
    render(syntax, language, text) {
      const code = syntax === "code";
      document.documentElement.setAttribute("data-code", String(code));
      layer.innerHTML = code ? `${toHtml(tokenize(text, language))}\n` : "";
      sync();
    },
    sync,
  };
}
