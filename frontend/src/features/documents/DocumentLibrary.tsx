import { Link } from "react-router-dom";
import { useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { requestError } from "../../lib/http";
import { completedURL, listDocuments, originalURL, uploadDocument } from "./api";

export function DocumentLibrary({ owner }: { owner: string }) {
  const [search, setSearch] = useState("");
  const form = useRef<HTMLFormElement>(null);
  const client = useQueryClient();
  const documents = useQuery({
    queryKey: ["documents", owner, search],
    queryFn: () => listDocuments(search),
  });
  const upload = useMutation({
    mutationFn: uploadDocument,
    onSuccess: async () => {
      form.current?.reset();
      setSearch("");
      await client.invalidateQueries({ queryKey: ["documents", owner] });
    },
  });

  return (
    <section className="mt-8 border-t border-outline/40 pt-6">
      <h2 className="mb-4 text-2xl font-bold">Documents</h2>
      <form
        ref={form}
        className="grid gap-3 rounded-lg bg-canvas p-4"
        onSubmit={(event) => {
          event.preventDefault();
          upload.mutate(new FormData(event.currentTarget));
        }}
      >
        <label>
          PDF file (up to 10 MiB)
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
      <label className="mt-6 block">
        Search by title
        <input
          className="account-input"
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </label>
      {documents.isPending && <p>Loading documents…</p>}
      {documents.isError && <p role="alert">{requestError(documents.error)}</p>}
      {documents.data?.length === 0 && (
        <p className="mt-4">
          {search
            ? "No matching documents."
            : "Your uploaded PDFs will appear here."}
        </p>
      )}
      <ul className="divide-y divide-outline/40">
        {documents.data?.map((doc) => (
          <li
            key={doc.id}
            className="flex flex-wrap items-center justify-between gap-3 py-4"
          >
            <div className="min-w-0">
              <h3 className="break-words font-semibold">{doc.title}</h3>
              <p className="text-sm">
                <span className="capitalize">{doc.status}</span> · {doc.pages}{" "}
                {doc.pages === 1 ? "page" : "pages"} ·{" "}
                {new Date(doc.createdAt).toLocaleDateString()}
              </p>
            </div>
            <div className="flex gap-4 text-brand underline">
              {doc.status === "draft" && (
                <Link to={`/documents/${doc.id}/edit`}>Edit draft</Link>
              )}
              {doc.status !== "draft" && (
                <Link to={`/documents/${doc.id}/progress`}>Track signing</Link>
              )}
              {doc.status === "completed" && (
                <a href={completedURL(doc.id) + "?download=1"}>Download signed PDF</a>
              )}
              <a
                href={originalURL(doc.id)}
                target="_blank"
                rel="noopener noreferrer"
              >
                Preview original
              </a>
              <a href={originalURL(doc.id) + "?download=1"}>Download original</a>
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
