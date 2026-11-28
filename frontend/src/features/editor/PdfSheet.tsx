import { useEffect, useRef, useState } from "react";
import { Document, Page, pdfjs } from "react-pdf";
import worker from "pdfjs-dist/build/pdf.worker.min.mjs?url";
import { originalURL } from "../documents/api";
import type { Recipient } from "./api";

pdfjs.GlobalWorkerOptions.workerSrc = worker;
export type Selection = { recipient: number; field: number };

type Props = {
  id?: number;
  source?: string;
  page: number;
  recipients: Recipient[];
  selected: Selection | null;
  onSelect: (selection: Selection) => void;
  onPlace: (x: number, y: number) => void;
};

export function PdfSheet({
  id,
  source,
  page,
  recipients,
  selected,
  onSelect,
  onPlace,
}: Props) {
  const container = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  const [rendered, setRendered] = useState(0);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) =>
      setWidth(Math.floor(entry.contentRect.width)),
    );
    if (container.current) observer.observe(container.current);
    return () => observer.disconnect();
  }, []);
  return (
    <div ref={container} className="min-w-0 border border-outline bg-white">
      <Document
        file={source ?? originalURL(id!)}
        error="Unable to load this PDF. Reload the editor to try again."
      >
        {width > 0 && (
          <div className="relative">
            <Page
              pageNumber={page}
              width={width}
              renderTextLayer={false}
              renderAnnotationLayer={false}
              onRenderSuccess={() => setRendered(page)}
            />
            {rendered === page && (
              <div
                className={
                  source
                    ? "absolute inset-0"
                    : "absolute inset-0 cursor-crosshair"
                }
                onClick={(event) => {
                  const rect = event.currentTarget.getBoundingClientRect();
                  onPlace(
                    (event.clientX - rect.left) / rect.width,
                    (event.clientY - rect.top) / rect.height,
                  );
                }}
              >
                {recipients.flatMap((r, ri) =>
                  r.fields.map(
                    (f, fi) =>
                      f.page === page && (
                        <button
                          type="button"
                          key={ri + ":" + fi}
                          title={f.type + " · " + r.name}
                          className={`absolute overflow-hidden border text-left text-xs font-bold text-ink ${selected?.recipient === ri && selected.field === fi ? "border-brand bg-teal-200/90 ring-2 ring-brand" : "border-brand bg-teal-100/80"}`}
                          style={{
                            left: f.x * 100 + "%",
                            top: f.y * 100 + "%",
                            width: f.width * 100 + "%",
                            height: f.height * 100 + "%",
                          }}
                          onClick={(e) => {
                            e.stopPropagation();
                            onSelect({ recipient: ri, field: fi });
                          }}
                        >
                          {f.type} · {r.name || "Recipient"}
                        </button>
                      ),
                  ),
                )}
              </div>
            )}
          </div>
        )}
      </Document>
    </div>
  );
}
