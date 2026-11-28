import { http } from "../../lib/http";

export const fieldTypes = [
  "signature",
  "initials",
  "name",
  "date",
  "email",
  "text",
  "checkbox",
] as const;
export type FieldType = (typeof fieldTypes)[number];
export type Field = {
  type: FieldType;
  page: number;
  required: boolean;
  x: number;
  y: number;
  width: number;
  height: number;
};
export type Recipient = { name: string; email: string; fields: Field[] };
export type Draft = {
  title: string;
  pages: number;
  status: string;
  expiresAt: string | null;
  version: number;
  recipients: Recipient[];
};
export async function loadDraft(id: number) {
  return (await http.get<Draft>(`/documents/${id}/editor`)).data;
}
export async function saveDraft(
  id: number,
  { version, expiresAt, recipients }: Draft,
) {
  return (
    await http.put<{ version: number }>(`/documents/${id}/editor`, {
      version,
      expiresAt,
      recipients,
    })
  ).data;
}
