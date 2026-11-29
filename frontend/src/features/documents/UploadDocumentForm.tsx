import { useRef } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { uploadDocument } from "./api";

export function UploadDocumentForm({
  owner,
  onUploaded,
}: {
  owner: string;
  onUploaded: () => void;
}) {
  const form = useRef<HTMLFormElement>(null);
  const client = useQueryClient();
  const upload = useMutation({
    mutationFn: uploadDocument,
    onSuccess: async () => {
      form.current?.reset();
      onUploaded();
      await client.invalidateQueries({ queryKey: ["documents", owner] });
    },
  });

  return (
    <section className="upload-panel" aria-labelledby="upload-title">
      <h2 id="upload-title">Upload a document</h2>
      <form
        ref={form}
        className="upload-form"
        onSubmit={(event) => {
          event.preventDefault();
          upload.mutate(new FormData(event.currentTarget));
        }}
      >
        <label>
          Choose PDF <span className="hint">Up to 10 MiB</span>
          <input
            className="account-input bg-white"
            type="file"
            name="file"
            accept=".pdf,application/pdf"
            required
          />
        </label>
        <label>
          Title (optional)
          <input
            className="account-input bg-white"
            name="title"
            maxLength={255}
            placeholder="Defaults to filename"
          />
        </label>
        <button
          className="account-button justify-self-start"
          disabled={upload.isPending}
        >
          {upload.isPending ? "Uploading…" : "Upload PDF"}
        </button>
        {upload.isError && <p role="alert">{requestError(upload.error)}</p>}
        {upload.isSuccess && <p role="status">Draft saved.</p>}
      </form>
    </section>
  );
}
