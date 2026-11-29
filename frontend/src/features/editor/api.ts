import { http } from "../../shared/http";

import type { Recipient } from "../../shared/pdf/fields";
export { fieldTypes } from "../../shared/pdf/fields";
export type { Field, FieldType, Recipient } from "../../shared/pdf/fields";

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
