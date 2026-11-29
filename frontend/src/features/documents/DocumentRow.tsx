import { Link } from "react-router-dom";
import { StatusBadge } from "../../shared/ui/StatusBadge";
import { completedURL, originalURL, type DocumentSummary } from "./api";

export function DocumentRow({ doc }: { doc: DocumentSummary }) {
  return (
    <li className="document-row">
      <div className="min-w-0">
        <h3 className="break-words font-semibold">{doc.title}</h3>
        <p className="text-sm">
          <StatusBadge status={doc.status} /> · {doc.pages}{" "}
          {doc.pages === 1 ? "page" : "pages"} ·{" "}
          {new Date(doc.createdAt).toLocaleDateString()}
        </p>
      </div>
      <div className="row-actions">
        {doc.status === "draft" && (
          <Link to={`/documents/${doc.id}/edit`}>Edit draft</Link>
        )}
        {doc.status !== "draft" && (
          <Link to={`/documents/${doc.id}/progress`}>Track signing</Link>
        )}
        {doc.status === "completed" && (
          <a href={completedURL(doc.id) + "?download=1"}>Download signed PDF</a>
        )}
        <a href={originalURL(doc.id)} target="_blank" rel="noopener noreferrer">
          Preview original
        </a>
        <a href={originalURL(doc.id) + "?download=1"}>Download original</a>
      </div>
    </li>
  );
}
