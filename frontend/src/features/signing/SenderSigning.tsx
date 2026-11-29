import { StatusBadge } from "../../shared/ui/StatusBadge";
import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { http, requestError } from "../../shared/http";
import { completedURL } from "../documents/api";
import { loadDraft, type Draft } from "../editor/api";

interface Progress {
  title: string;
  status: string;
  expiresAt: string | null;
  finalizationRetryAt: string | null;
  recipients: {
    id: number;
    name: string;
    email: string;
    status: string;
    delivery: string;
  }[];
  events: { type: string; recipient: string | null; at: string }[];
}
function SendForm({ id, draft }: { id: number; draft: Draft }) {
  const navigate = useNavigate();
  const [subject, setSubject] = useState(
    ("Please sign " + draft.title).slice(0, 200),
  );
  const [message, setMessage] = useState("");
  const send = useMutation({
    mutationFn: () =>
      http.post(`/documents/${id}/send`, {
        subject,
        message,
        version: draft.version,
      }),
    onSuccess: () => navigate(`/documents/${id}/progress`, { replace: true }),
  });
  return (
    <form
      className="max-w-2xl space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        send.mutate();
      }}
    >
      <Link className="account-link" to={`/documents/${id}/edit`}>
        Back to editor
      </Link>
      <h1 className="account-title">Review and send</h1>
      <h2 className="text-xl font-semibold">{draft.title}</h2>
      <ul>
        {draft.recipients.map((r) => (
          <li key={r.email}>
            {r.name} · {r.email} · {r.fields.length} fields
          </li>
        ))}
      </ul>
      <p>
        {draft.expiresAt
          ? "Expires " + new Date(draft.expiresAt).toLocaleString()
          : "No document expiration"}
      </p>
      <label className="block">
        Email subject
        <input
          className="account-input"
          required
          maxLength={200}
          value={subject}
          onChange={(e) => setSubject(e.target.value)}
        />
      </label>
      <label className="block">
        Message
        <textarea
          className="account-input"
          maxLength={10000}
          value={message}
          onChange={(e) => setMessage(e.target.value)}
        />
      </label>
      <p>
        Sending locks this draft and emails each recipient a private invitation.
      </p>
      <button disabled={send.isPending} className="account-button">
        Send invitations
      </button>
      {send.isError && <p role="alert">{requestError(send.error)}</p>}
    </form>
  );
}
function ProgressView({ id }: { id: number }) {
  const client = useQueryClient();
  const queryKey = ["signing-progress", id];
  const query = useQuery({
    queryKey,
    queryFn: async () =>
      (await http.get<Progress>(`/documents/${id}/progress`)).data,
    refetchInterval: 5000,
    retry: false,
    gcTime: 0,
  });
  const change = useMutation({
    mutationFn: (path: string) => http.post(`/documents/${id}/${path}`, {}),
    onSuccess: () => client.invalidateQueries({ queryKey }),
  });
  if (!query.data)
    return (
      <p>{query.isError ? requestError(query.error) : "Loading progress…"}</p>
    );
  const d = query.data,
    active = ["sent", "viewed"].includes(d.status);
  return (
    <div className="space-y-5">
      <Link className="account-link" to="/dashboard">
        Back to documents
      </Link>
      <h1 className="account-title">{d.title}</h1>
      <StatusBadge status={d.status} />
      {d.status === "signed" && (
        <p role="status">{d.finalizationRetryAt
          ? "PDF preparation was delayed. The server will retry automatically."
          : "Preparing the completed PDF…"}</p>
      )}
      {d.status === "completed" && <div className="flex flex-wrap gap-4">
        <a className="text-brand underline" target="_blank" rel="noreferrer" href={completedURL(id)}>Preview signed PDF</a>
        <a className="text-brand underline" href={completedURL(id) + "?download=1"}>Download signed PDF</a>
      </div>}
      {d.expiresAt && <p>Expires {new Date(d.expiresAt).toLocaleString()}</p>}
      <h2 className="text-xl font-bold">Recipients</h2>
      <ul className="divide-y divide-outline">
        {d.recipients.map((r) => (
          <li className="py-3" key={r.id}>
            <strong>{r.name}</strong> · {r.email}
            <p>
              Signing: {r.status} · Email: {r.delivery}
            </p>
            {active && ["sent", "viewed"].includes(r.status) && (
              <button
                className="account-link"
                disabled={change.isPending || r.delivery === "queued"}
                onClick={() => change.mutate(`recipients/${r.id}/resend`)}
              >
                Resend invitation
              </button>
            )}
          </li>
        ))}
      </ul>
      <h2 className="text-xl font-bold">History</h2>
      <ol className="activity-list">
        {d.events.map((e, i) => (
          <li key={i}>
            {new Date(e.at).toLocaleString()} · {e.type.replaceAll("_", " ")}{" "}
            {e.recipient && "· " + e.recipient}
          </li>
        ))}
      </ol>
      {active && (
        <button
          className="text-red-800 underline"
          disabled={change.isPending}
          onClick={() => {
            if (
              window.confirm(
                "Void this request and close signing for all recipients?",
              )
            )
              change.mutate("void");
          }}
        >
          Void request
        </button>
      )}
      {change.isError && <p role="alert">{requestError(change.error)}</p>}
    </div>
  );
}
function Review({ id }: { id: number }) {
  const query = useQuery({
    queryKey: ["draft-review", id],
    queryFn: () => loadDraft(id),
    retry: false,
    gcTime: 0,
  });
  if (!query.data)
    return (
      <p>{query.isError ? requestError(query.error) : "Loading draft…"}</p>
    );
  if (query.data.status !== "draft") return <ProgressView id={id} />;
  return <SendForm id={id} draft={query.data} />;
}
export default function SenderSigning({
  review = false,
}: {
  review?: boolean;
}) {
  const id = Number(useParams().id);
  return review ? <Review key={id} id={id} /> : <ProgressView id={id} />;
}
