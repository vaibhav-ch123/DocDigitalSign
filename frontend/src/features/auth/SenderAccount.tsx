import { DocumentLibrary } from "../documents/DocumentLibrary";
import { Navigate } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { requestError } from "../../shared/http";
import { currentSender, logout } from "./api";
import { CredentialsForm } from "./CredentialsForm";

export function SenderAccount({
  protectedRoute = false,
}: {
  protectedRoute?: boolean;
}) {
  const client = useQueryClient();
  const session = useQuery({
    queryKey: ["sender"],
    queryFn: currentSender,
    retry: false,
  });
  const signOut = useMutation({
    mutationFn: logout,
    onSuccess: () => client.setQueryData(["sender"], null),
  });

  if (session.isPending) return <p>Loading account…</p>;
  if (session.isError)
    return (
      <p>
        Could not load your account.{" "}
        <button className="account-button" onClick={() => session.refetch()}>
          Try again
        </button>
      </p>
    );
  if (!session.data) {
    return protectedRoute ? (
      <Navigate to="/login" replace />
    ) : (
      <CredentialsForm mode="login" />
    );
  }
  if (!protectedRoute) return <Navigate to="/dashboard" replace />;
  return (
    <>
      <div className="workspace-heading">
        <div>
          <h1 className="account-title">Document workspace</h1>
          <p className="mb-4">
            Signed in as <strong>{session.data.name}</strong>·
            {session.data.email}
          </p>
        </div>
        {signOut.isError && (
          <p className="text-red-800" role="alert">
            {requestError(signOut.error)}
          </p>
        )}
        <button
          className="secondary-button"
          disabled={signOut.isPending}
          onClick={() => signOut.mutate()}
        >
          Log out
        </button>
      </div>
      <DocumentLibrary key={session.data.email} owner={session.data.email} />
    </>
  );
}
