import axios from "axios";

export const http = axios.create({ baseURL: "/api" });

export function requestError(error: unknown): string {
  if (axios.isAxiosError(error) && typeof error.response?.data === "string") {
    return error.response.data;
  }
  return "Request failed. Please try again.";
}
