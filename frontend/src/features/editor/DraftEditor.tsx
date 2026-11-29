import { useState } from "react";
import { Link, Navigate, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import axios from "axios";
import { requestError } from "../../shared/http";
import {
  fieldTypes,
  loadDraft,
  saveDraft,
  type Draft,
  type Field,
  type FieldType,
  type Recipient,
} from "./api";
import { originalURL } from "../documents/api";
import { PdfSheet, type Selection } from "../../shared/pdf/PdfSheet";

export default function DraftEditor() {
  const id = Number(useParams().id);
  const query = useQuery({
    queryKey: ["draft-editor", id],
    queryFn: () => loadDraft(id),
    retry: false,
    gcTime: 0,
  });
  if (query.isPending) return <p>Loading draft…</p>;
  if (query.isError) {
    if (axios.isAxiosError(query.error) && query.error.response?.status === 401)
      return <Navigate to="/login" replace />;
    return (
      <p role="alert">
        Could not open this draft.{" "}
        <Link to="/dashboard">Back to documents</Link>
      </p>
    );
  }
  if (query.data.status !== "draft")
    return (
      <p>
        Only drafts can be edited.{" "}
        <Link to="/dashboard">Back to documents</Link>
      </p>
    );
  return <Editor key={id} id={id} initial={query.data} />;
}

function localDate(value: string | null) {
  if (!value) return "";
  const date = new Date(value);
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
}
const bounded = (value: number, max: number) =>
  Math.round(Math.max(0, Math.min(value, max)) * 100000) / 100000;

function Editor({ id, initial }: { id: number; initial: Draft }) {
  const [draft, setDraft] = useState(initial);
  const [dirty, setDirty] = useState(false);
  const [active, setActive] = useState(0);
  const [page, setPage] = useState(1);
  const [type, setType] = useState<FieldType>("signature");
  const [selected, setSelected] = useState<Selection | null>(null);
  const field =
    selected && draft.recipients[selected.recipient]?.fields[selected.field];
  const save = useMutation({
    mutationFn: () => saveDraft(id, draft),
    onSuccess: ({ version }) => {
      setDraft((d) => ({ ...d, version }));
      setDirty(false);
    },
  });
  function update(patch: Partial<Draft>) {
    setDirty(true);
    save.reset();
    setDraft({ ...draft, ...patch });
  }
  function recipient(index: number, patch: Partial<Recipient>) {
    update({
      recipients: draft.recipients.map((r, i) =>
        i === index ? { ...r, ...patch } : r,
      ),
    });
  }
  function editField(patch: Partial<Field>) {
    if (!selected) return;
    const r = draft.recipients[selected.recipient];
    recipient(selected.recipient, {
      fields: r.fields.map((f, i) =>
        i === selected.field ? { ...f, ...patch } : f,
      ),
    });
  }
  function place(x: number, y: number) {
    if (field) {
      editField({
        x: bounded(x, 1 - field.width),
        y: bounded(y, 1 - field.height),
      });
      return;
    }
    const r = draft.recipients[active];
    if (!r) return;
    const width = type === "checkbox" ? 0.04 : 0.22;
    const height = 0.045;
    recipient(active, {
      fields: [
        ...r.fields,
        {
          type,
          page,
          width,
          height,
          x: bounded(x, 1 - width),
          y: bounded(y, 1 - height),
          required: true,
        },
      ],
    });
  }
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Link className="text-brand underline" to="/dashboard">
        Back to documents
      </Link>
      <div className="my-5 flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-3xl font-bold">{draft.title}</h1>
        {!dirty && !save.isPending && (
          <Link className="account-link" to={`/documents/${id}/send`}>
            Review and send
          </Link>
        )}
        <button className="account-button" disabled={save.isPending}>
          {save.isPending ? "Saving…" : "Save draft"}
        </button>
      </div>
      {save.isError && (
        <p role="alert" className="text-red-800">
          {requestError(save.error)}
        </p>
      )}
      {save.isSuccess && <p role="status">Draft saved.</p>}
      <fieldset
        disabled={save.isPending}
        className="grid min-w-0 gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]"
      >
        <aside className="tool-panel space-y-4">
          <label className="block">
            Expiration (local time)
            <input
              className="account-input"
              type="datetime-local"
              value={localDate(draft.expiresAt)}
              onChange={(e) =>
                update({
                  expiresAt: e.target.value
                    ? new Date(e.target.value).toISOString()
                    : null,
                })
              }
            />
          </label>
          <h2 className="text-xl font-bold">Recipients</h2>
          {draft.recipients.map((r, i) => (
            <fieldset
              className="grid gap-2 rounded border border-outline p-3"
              key={i}
            >
              <legend>Recipient {i + 1}</legend>
              <label>
                Name
                <input
                  required
                  className="account-input"
                  value={r.name}
                  onChange={(e) => recipient(i, { name: e.target.value })}
                />
              </label>
              <label>
                Email
                <input
                  required
                  type="email"
                  className="account-input"
                  value={r.email}
                  onChange={(e) => recipient(i, { email: e.target.value })}
                />
              </label>
              <button
                type="button"
                className="text-left text-red-800 underline"
                onClick={() => {
                  if (
                    r.fields.length &&
                    !window.confirm("Remove this recipient and their fields?")
                  )
                    return;
                  update({
                    recipients: draft.recipients.filter((_, n) => n !== i),
                  });
                  setActive(0);
                  setSelected(null);
                }}
              >
                Remove recipient
              </button>
            </fieldset>
          ))}
          <button
            type="button"
            className="account-button"
            onClick={() => {
              update({
                recipients: [
                  ...draft.recipients,
                  { name: "", email: "", fields: [] },
                ],
              });
              setActive(draft.recipients.length);
              setSelected(null);
            }}
          >
            Add recipient
          </button>
          <h2 className="text-xl font-bold">
            {field ? "Edit field" : "Place fields"}
          </h2>
          <label className="block">
            Assigned to
            <select
              className="account-input"
              value={selected?.recipient ?? active}
              onChange={(e) => {
                const target = Number(e.target.value);
                setActive(target);
                if (field && selected && target !== selected.recipient) {
                  const index = draft.recipients[target].fields.length;
                  update({
                    recipients: draft.recipients.map((r, i) =>
                      i === target
                        ? { ...r, fields: [...r.fields, field] }
                        : i === selected.recipient
                          ? {
                              ...r,
                              fields: r.fields.filter(
                                (_, n) => n !== selected.field,
                              ),
                            }
                          : r,
                    ),
                  });
                  setSelected({ recipient: target, field: index });
                }
              }}
            >
              {draft.recipients.map((r, i) => (
                <option key={i} value={i}>
                  {r.name || "Recipient " + (i + 1)}
                </option>
              ))}
            </select>
          </label>
          <label className="block">
            Field type
            <select
              className="account-input"
              value={field?.type ?? type}
              onChange={(e) =>
                field
                  ? editField({ type: e.target.value as FieldType })
                  : setType(e.target.value as FieldType)
              }
            >
              {fieldTypes.map((t) => (
                <option key={t}>{t}</option>
              ))}
            </select>
          </label>
          {field && selected && (
            <>
              {(["width", "height"] as const).map((axis) => (
                <label key={axis} className="block capitalize">
                  {axis}
                  <input
                    type="range"
                    className="w-full"
                    min="0.01"
                    max="1"
                    step="0.005"
                    value={field[axis]}
                    onChange={(e) => {
                      const size = Number(e.target.value);
                      editField(
                        axis === "width"
                          ? { width: size, x: bounded(field.x, 1 - size) }
                          : { height: size, y: bounded(field.y, 1 - size) },
                      );
                    }}
                  />
                </label>
              ))}
              <label className="block">
                <input
                  type="checkbox"
                  checked={field.required}
                  onChange={(e) => editField({ required: e.target.checked })}
                />{" "}
                Required
              </label>
              <div className="flex gap-4">
                <button
                  type="button"
                  className="underline"
                  onClick={() => setSelected(null)}
                >
                  Done editing field
                </button>
                <button
                  type="button"
                  className="text-red-800 underline"
                  onClick={() => {
                    recipient(selected.recipient, {
                      fields: draft.recipients[
                        selected.recipient
                      ].fields.filter((_, i) => i !== selected.field),
                    });
                    setSelected(null);
                  }}
                >
                  Delete field
                </button>
              </div>
            </>
          )}
        </aside>
        <div className="pdf-workbench min-w-0">
          <nav
            className="mb-3 flex items-center justify-between"
            aria-label="PDF pages"
          >
            <button
              type="button"
              disabled={page === 1}
              onClick={() => {
                setPage(page - 1);
                setSelected(null);
              }}
            >
              Previous
            </button>
            <span>
              Page {page} of {draft.pages}
            </span>
            <button
              type="button"
              disabled={page === draft.pages}
              onClick={() => {
                setPage(page + 1);
                setSelected(null);
              }}
            >
              Next
            </button>
          </nav>
          <p className="mb-2 text-sm">
            {!draft.recipients.length
              ? "Add a recipient to place fields."
              : field
                ? "Click an empty spot to move the selected field."
                : "Click the PDF to place a field. Select an existing field to edit it."}
          </p>
          <PdfSheet
            source={originalURL(id)} editable
            page={page}
            recipients={draft.recipients}
            selected={selected}
            onSelect={setSelected}
            onPlace={place}
          />
        </div>
      </fieldset>
    </form>
  );
}
