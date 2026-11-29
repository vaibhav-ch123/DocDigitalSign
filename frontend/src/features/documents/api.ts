import { http } from "../../shared/http";

export type DocumentSummary = {
  id: number;
  title: string;
  status: string;
  createdAt: string;
  pages: number;
  sizeBytes: number;
};

export async function listDocuments(query: string) {
  const response = await http.get<DocumentSummary[]>("/documents", { params: { q: query } });
  return response.data;
}

export async function uploadDocument(form: FormData) {
  await http.post("/documents", form, { headers: { "X-Requested-With": "XMLHttpRequest" } });
}

export function originalURL(id: number) {
  return "/api/documents/" + id + "/original";
}

export function completedURL(id: number) {
  return "/api/documents/" + id + "/completed";
}
