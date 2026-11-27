import { Navigate, Route, Routes } from "react-router-dom";
import { CredentialsForm } from "../features/auth/CredentialsForm";
import { SenderAccount } from "../features/auth/SenderAccount";
import { VerifyEmail } from "../features/auth/VerifyEmail";

export function App() {
  return <main className="min-h-screen bg-canvas font-sans text-ink">
    <header className="bg-brand-dark px-[5vw] py-5 text-xl font-bold text-white">DocDigitalSign</header>
    <section className="mx-auto my-[9vh] w-[90%] max-w-md rounded-2xl border border-[#cddbd7] bg-white p-8">
      <Routes>
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="/register" element={<CredentialsForm mode="register" />} />
        <Route path="/verify" element={<VerifyEmail />} />
        <Route path="/login" element={<SenderAccount />} />
        <Route path="/dashboard" element={<SenderAccount protectedRoute />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </section>
  </main>;
}
