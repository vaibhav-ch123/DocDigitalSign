import axios from "axios";
import { http } from "../../shared/http";

export type Sender = { name: string; email: string };

export async function currentSender(): Promise<Sender | null> {
  try {
    return (await http.get<Sender>("/me")).data;
  } catch (error) {
    if (axios.isAxiosError(error) && error.response?.status === 401) return null;
    throw error;
  }
}

export function submitCredentials(mode: "login" | "register", form: FormData) {
  return http.post("/" + mode, Object.fromEntries(form));
}

export function verifyEmail(token: string) {
  return http.post("/verify", { token });
}

export function resendVerification(email: string) {
  return http.post("/resend-verification", { email });
}

export function logout() {
  return http.post("/logout", {});
}
