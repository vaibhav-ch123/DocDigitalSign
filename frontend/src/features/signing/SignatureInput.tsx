import { useEffect, useRef, useState, type PointerEvent } from "react";
export type Answer = {
  method?: string;
  text?: string;
  image?: string;
  checked?: boolean;
};
export function SignatureInput({
  value,
  set,
}: {
  value: Answer;
  set: (v: Answer) => void;
}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const [error, setError] = useState("");
  const moving = useRef(false);
  const method = value.method || "typed";
  useEffect(() => {
    if (method !== "drawn" || !value.image) return;
    const image = new Image();
    image.onload = () => {
      const c = canvas.current?.getContext("2d");
      if (c) {
        c.clearRect(0, 0, 600, 180);
        c.drawImage(image, 0, 0);
      }
    };
    image.src = "data:image/png;base64," + value.image;
    return () => {
      image.onload = null;
    };
  }, [method, value.image]);
  function point(e: PointerEvent<HTMLCanvasElement>) {
    const el = e.currentTarget,
      b = el.getBoundingClientRect();
    return [
      ((e.clientX - b.left) * el.width) / b.width,
      ((e.clientY - b.top) * el.height) / b.height,
    ] as const;
  }
  return (
    <div className="space-y-3">
      <label>
        Signature method
        <select
          className="account-input"
          value={method}
          onChange={(e) => {
            set({ method: e.target.value });
            setError("");
          }}
        >
          <option value="typed">Type</option>
          <option value="drawn">Draw</option>
          <option value="uploaded">Upload</option>
        </select>
      </label>
      {method === "typed" && (
        <label className="block">
          Type your signature
          <input
            className="account-input"
            value={value.text || ""}
            onChange={(e) => set({ method, text: e.target.value })}
          />
        </label>
      )}
      {method === "drawn" && (
        <>
          <canvas
            ref={canvas}
            width={600}
            height={180}
            aria-label="Draw your signature"
            className="w-full touch-none border border-outline bg-contain bg-center bg-no-repeat"
            onPointerDown={(e) => {
              const el = e.currentTarget,
                c = el.getContext("2d")!;
              el.setPointerCapture(e.pointerId);
              moving.current = true;
              c.lineWidth = 3;
              c.lineCap = "round";
              const [x, y] = point(e);
              c.beginPath();
              c.arc(x, y, 1.5, 0, 2 * Math.PI);
              c.fill();
              c.beginPath();
              c.moveTo(x, y);
            }}
            onPointerMove={(e) => {
              if (moving.current) {
                const c = e.currentTarget.getContext("2d")!;
                c.lineTo(...point(e));
                c.stroke();
              }
            }}
            onPointerUp={(e) => {
              if (moving.current) {
                moving.current = false;
                set({
                  method,
                  image: e.currentTarget.toDataURL().split(",")[1],
                });
              }
            }}
            onPointerCancel={() => {
              moving.current = false;
            }}
          />
          <button
            type="button"
            className="underline"
            onClick={() => {
              canvas.current?.getContext("2d")?.clearRect(0, 0, 600, 180);
              set({ method });
            }}
          >
            Clear drawing
          </button>
        </>
      )}
      {method === "uploaded" && (
        <label className="block">
          Signature image (PNG or JPEG, up to 1 MiB)
          <input
            type="file"
            className="account-input"
            accept="image/png,image/jpeg"
            onChange={async (e) => {
              const file = e.target.files?.[0];
              if (!file) return;
              if (file.size > 1048576) {
                setError("Choose an image under 1 MiB");
                return;
              }
              try {
                const result = await new Promise<string>((resolve, reject) => {
                  const reader = new FileReader();
                  reader.onload = () => resolve(String(reader.result));
                  reader.onerror = reject;
                  reader.readAsDataURL(file);
                });
                set({ method, image: result.split(",")[1] });
                setError("");
              } catch {
                setError("Could not read this image");
              }
            }}
          />
          {value.image && (
            <img
              className="max-h-24"
              alt="Uploaded signature"
              src={
                "data:image/" +
                (value.image.startsWith("/9j/") ? "jpeg" : "png") +
                ";base64," +
                value.image
              }
            />
          )}
        </label>
      )}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
