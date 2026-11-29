import { AppLayout } from "./AppLayout";
import { lazy, Suspense } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { CredentialsForm } from "../features/auth/CredentialsForm";
import { SenderAccount } from "../features/auth/SenderAccount";
import { VerifyEmail } from "../features/auth/VerifyEmail";

const DraftEditor = lazy(() => import("../features/editor/DraftEditor"));

const SenderSigning = lazy(() => import("../features/signing/SenderSigning"));
const RecipientSigning = lazy(
  () => import("../features/signing/RecipientSigning"),
);

export function App() {
  return (
    <AppLayout>
      <Routes>
        <Route path="/" element={<Navigate to="/dashboard" replace />} />
        <Route path="/register" element={<CredentialsForm mode="register" />} />
        <Route path="/verify" element={<VerifyEmail />} />
        <Route path="/login" element={<SenderAccount />} />
        <Route
          path="/documents/:id/edit"
          element={
            <Suspense fallback={<p>Loading editor…</p>}>
              <DraftEditor />
            </Suspense>
          }
        />
        <Route
          path="/documents/:id/send"
          element={
            <Suspense fallback={<p>Loading draft…</p>}>
              <SenderSigning review />
            </Suspense>
          }
        />
        <Route
          path="/documents/:id/progress"
          element={
            <Suspense fallback={<p>Loading progress…</p>}>
              <SenderSigning />
            </Suspense>
          }
        />
        <Route
          path="/sign"
          element={
            <Suspense fallback={<p>Opening invitation…</p>}>
              <RecipientSigning />
            </Suspense>
          }
        />
        <Route
          path="/sign/:id"
          element={
            <Suspense fallback={<p>Loading signing session…</p>}>
              <RecipientSigning />
            </Suspense>
          }
        />
        <Route path="/dashboard" element={<SenderAccount protectedRoute />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </AppLayout>
  );
}
