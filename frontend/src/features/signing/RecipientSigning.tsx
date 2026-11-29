import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import axios from "axios";
import { http, requestError } from "../../shared/http";
import type { Field } from "../../shared/pdf/fields";
import { PdfSheet } from "../../shared/pdf/PdfSheet";
import { SignatureInput, type Answer } from "./SignatureInput";

type Review = {
  title: string;
  pages: number;
  name: string;
  email: string;
  fields: (Field & { id: number })[];
};
function Invitation() {
  const navigate = useNavigate();
  const [token] = useState(() => window.location.hash.slice(1));
  const start = useMutation({
    mutationFn: async () =>
      (await http.post<{ id: number }>("/signing/open", { token })).data,
    onSuccess: (s) => navigate("/sign/" + s.id, { replace: true }),
  });
  return (
    <>
      <h1 className="account-title">Signing invitation</h1>
      <p>Verify your email to review and sign this document.</p>
      <button
        className="account-button mt-4"
        disabled={!token || start.isPending}
        onClick={() => start.mutate()}
      >
        Email me a code
      </button>
      {!token && <p>Open the link in your invitation email.</p>}
      {start.isError && <p role="alert">{requestError(start.error)}</p>}
    </>
  );
}
function Code({ id, onSuccess }: { id: string; onSuccess: () => void }) {
  const [code, setCode] = useState("");
  const verify = useMutation({
    mutationFn: () => http.post(`/signing/${id}/verify`, { code }),
    onSuccess,
  });
  return (
    <form
      className="max-w-md space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        verify.mutate();
      }}
    >
      <h1 className="account-title">Verify your email</h1>
      <label>
        Six-digit code
        <input
          className="account-input"
          required
          autoComplete="one-time-code"
          inputMode="numeric"
          pattern="[0-9]{6}"
          value={code}
          onChange={(e) => setCode(e.target.value)}
        />
      </label>
      <button className="account-button" disabled={verify.isPending}>
        Verify and review
      </button>
      <p>
        Need another code? Reopen your original invitation after one minute.
      </p>
      {verify.isError && <p role="alert">{requestError(verify.error)}</p>}
    </form>
  );
}
function ReviewForm({ id, d }: { id: string; d: Review }) {
  const [page, setPage] = useState(1),
    [index, setIndex] = useState(0),
    [consent, setConsent] = useState(false);
  const [answers, setAnswers] = useState<Record<number, Answer>>({});
  const [result, setResult] = useState("");
  const action = useMutation({
    mutationFn: async (kind: "submit" | "decline") => {
      await http.post(`/signing/${id}/${kind}`, { answers, consent });
      return kind;
    },
    onSuccess: (kind) =>
      setResult(
        kind === "submit"
          ? "Your signature has been recorded."
          : "You declined this document.",
      ),
  });
  if (result)
    return (
      <h1 role="status" className="account-title">
        {result}
      </h1>
    );
  const field = d.fields[index],
    answer = answers[field.id] || {};
  function set(value: Answer) {
    setAnswers((old) => ({ ...old, [field.id]: value }));
  }
  function select(i: number) {
    setIndex(i);
    setPage(d.fields[i].page);
  }
  return (
    <div className="space-y-4">
      <h1 className="account-title">{d.title}</h1>
      <p>
        Signing as {d.name} · {d.email}
      </p>
      <div className="grid min-w-0 gap-5 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <section className="pdf-workbench min-w-0">
          <nav className="mb-2 flex justify-between">
            <button disabled={page <= 1} onClick={() => setPage(page - 1)}>
              Previous page
            </button>
            <span>
              Page {page} of {d.pages}
            </span>
            <button
              disabled={page >= d.pages}
              onClick={() => setPage(page + 1)}
            >
              Next page
            </button>
          </nav>
          <PdfSheet
            source={`/api/signing/${id}/pdf`}
            page={page}
            recipients={[d]}
            selected={{ recipient: 0, field: index }}
            onPlace={() => {}}
            onSelect={(s) => select(s.field)}
          />
        </section>
        <section className="tool-panel space-y-4">
          <label>
            Your fields
            <select
              className="account-input"
              value={index}
              onChange={(e) => select(Number(e.target.value))}
            >
              {d.fields.map((f, i) => (
                <option key={f.id} value={i}>
                  {i + 1}. {f.type} · page {f.page}
                  {f.required ? " (required)" : ""}
                </option>
              ))}
            </select>
          </label>
          <div key={field.id}>
            <h2 className="mb-2 text-lg font-bold capitalize">
              {field.type} {field.required ? "(required)" : "(optional)"}
            </h2>
            {["signature", "initials"].includes(field.type) ? (
              <SignatureInput value={answer} set={set} />
            ) : field.type === "checkbox" ? (
              <label>
                <input
                  type="checkbox"
                  checked={!!answer.checked}
                  onChange={(e) => set({ checked: e.target.checked })}
                />{" "}
                Check this box
              </label>
            ) : (
              <input
                className="account-input"
                aria-label={field.type}
                type={
                  ["email", "date"].includes(field.type) ? field.type : "text"
                }
                value={answer.text || ""}
                onChange={(e) => set({ text: e.target.value })}
              />
            )}
          </div>
          {index < d.fields.length - 1 && (
            <button className="account-link" onClick={() => select(index + 1)}>
              Next field
            </button>
          )}
          <label className="block">
            <input
              type="checkbox"
              checked={consent}
              onChange={(e) => setConsent(e.target.checked)}
            />{" "}
            I agree to sign this document electronically.
          </label>
          <button
            className="account-button"
            disabled={!consent || action.isPending}
            onClick={() => action.mutate("submit")}
          >
            Finish signing
          </button>
          <button
            className="block text-red-800 underline"
            disabled={action.isPending}
            onClick={() => {
              if (
                window.confirm(
                  "Decline this document and close the signing request?",
                )
              )
                action.mutate("decline");
            }}
          >
            Decline document
          </button>
          {action.isError && <p role="alert">{requestError(action.error)}</p>}
        </section>
      </div>
    </div>
  );
}
function Session({ id }: { id: string }) {
  const review = useQuery({
    queryKey: ["recipient-review", id],
    queryFn: async () => (await http.get<Review>(`/signing/${id}/review`)).data,
    retry: false,
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (review.data) return <ReviewForm id={id} d={review.data} />;
  if (axios.isAxiosError(review.error) && review.error.response?.status === 403)
    return <Code id={id} onSuccess={() => void review.refetch()} />;
  return (
    <p>{review.isError ? requestError(review.error) : "Opening document…"}</p>
  );
}
export default function RecipientSigning() {
  const { id } = useParams();
  return id ? <Session key={id} id={id} /> : <Invitation />;
}
