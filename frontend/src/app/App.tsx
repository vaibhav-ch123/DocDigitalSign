import { lazy, Suspense } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { CredentialsForm } from "../features/auth/CredentialsForm";
import { SenderAccount } from "../features/auth/SenderAccount";
import { VerifyEmail } from "../features/auth/VerifyEmail";

const DraftEditor = lazy(() => import("../features/editor/DraftEditor"));

export function App() {
  const path = useLocation().pathname;
  return <main className="min-h-screen bg-canvas font-sans text-ink">
    <header className="bg-brand-dark px-[5vw] py-5 text-xl font-bold text-white">DocDigitalSign</header>
    <section className={`mx-auto my-[9vh] w-[90%] rounded-2xl border border-[#cddbd7] bg-white p-8 ${path.startsWith("/documents/") ? "max-w-7xl" : path === "/dashboard" ? "max-w-4xl" : "max-w-md"}`}>
      <Routes>
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="/register" element={<CredentialsForm mode="register" />} />
        <Route path="/verify" element={<VerifyEmail />} />
        <Route path="/login" element={<SenderAccount />} />
        <Route path="/documents/:id/edit" element={<Suspense fallback={<p>Loading editor…</p>}><DraftEditor /></Suspense>} />
        <Route path="/dashboard" element={<SenderAccount protectedRoute />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </section>
  </main>;
}
