import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { DocumentRow } from "./DocumentRow";
import { UploadDocumentForm } from "./UploadDocumentForm";
import { listDocuments } from "./api";

export function DocumentLibrary({ owner }: { owner: string }) {
  const [search, setSearch] = useState("");
  const documents = useQuery({
    queryKey: ["documents", owner, search],
    queryFn: () => listDocuments(search),
  });
  return (
    <div className="library-layout">
      <section className="library-panel" aria-labelledby="library-title">
        <h2 id="library-title">Your documents</h2>
        <label className="search-label">
          <span className="sr-only">Search documents by title</span>
          <input
            className="account-input"
            type="search"
            placeholder="Search by title…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </label>
        {documents.isPending && <p role="status">Loading documents…</p>}
        {documents.isError && (
          <p role="alert">{requestError(documents.error)}</p>
        )}
        {documents.data?.length === 0 && (
          <div className="empty-library" role="status">
            <h3>{search ? "No matching documents" : "No documents yet"}</h3>
            <p>
              {search
                ? "Try another title."
                : "Upload a PDF to create your first draft."}
            </p>
            {search && (
              <button
                type="button"
                className="account-link"
                onClick={() => setSearch("")}
              >
                Clear search
              </button>
            )}
          </div>
        )}
        <ul>
          {documents.data?.map((doc) => (
            <DocumentRow key={doc.id} doc={doc} />
          ))}
        </ul>
      </section>
      <UploadDocumentForm owner={owner} onUploaded={() => setSearch("")} />
    </div>
  );
}
